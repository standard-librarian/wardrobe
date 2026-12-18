package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"strings"
	"time"

	"github.com/standard-librarian/wardrobe/internal/avatar"
	"github.com/standard-librarian/wardrobe/internal/catalog"
)

func (a *App) runAvatar(args []string) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		a.printAvatarUsage()
		return 0
	}

	switch args[0] {
	case "set-ref", "ref":
		return a.runAvatarSetRef(args[1:])
	case "status":
		return a.runAvatarStatus(args[1:])
	case "prompt":
		return a.runAvatarPrompt(args[1:])
	case "import":
		return a.runAvatarImport(args[1:])
	case "generate", "gen":
		return a.runAvatarGenerate(args[1:])
	case "cache":
		return a.runAvatarCache(args[1:])
	default:
		fmt.Fprintf(a.Stderr, "wardrobe avatar: unknown subcommand %q\n\n", args[0])
		a.printAvatarUsage()
		return 2
	}
}

func (a *App) printAvatarUsage() {
	fmt.Fprint(a.Stdout, `wardrobe avatar - 3D reference-image avatar generation, caching & import

Usage:
  wardrobe avatar <subcommand> [flags]

Subcommands:
  set-ref <path>       Set default reference 3D avatar PNG/JPEG (or --clear)
  status [preset]      Show reference image, cache key, and cache hit/miss state
  prompt [preset]      Output exact outfit prompt + reference image path (subscription-safe)
  import [preset]      Import a generated 3D avatar PNG/JPEG into the outfit cache (--file <path>)
  generate [preset]    Generate & cache 3D avatar via official Gemini API (requires GEMINI_API_KEY)
  cache                List cached 3D avatars (--clear to remove all cached avatars)

Two 100% Google-ToS-compliant workflows:
  1. Subscription-safe (no API key needed):
       wardrobe avatar set-ref /path/to/avatar.png
       wardrobe avatar prompt casual
       # Generate the image using your Gemini / Antigravity subscription UI or tool
       wardrobe avatar import casual --file /path/to/generated.png
       wardrobe export casual   # Automatically uses cached 3D avatar!

  2. Official Gemini API (Google AI Studio key):
       export GEMINI_API_KEY="your-official-api-key"
       wardrobe avatar generate casual --ref /path/to/avatar.png
       wardrobe export casual
`)
}

func (a *App) runAvatarSetRef(args []string) int {
	fs := flag.NewFlagSet("avatar set-ref", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	modelFlag := fs.String("model", "", "Default official Gemini image model (e.g. gemini-2.5-flash-image)")
	styleFlag := fs.String("style", "", "Optional 3D rendering style hint")
	clearFlag := fs.Bool("clear", false, "Clear saved default reference image")
	asJSON := fs.Bool("json", false, "Output as JSON")
	if err := parseFlagsAnyOrder(fs, args); err != nil {
		return 2
	}

	st, err := catalog.Open()
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar set-ref: %v\n", err)
		return 1
	}
	cfg, err := avatar.LoadConfig(st.Paths.AvatarConfig)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar set-ref: %v\n", err)
		return 1
	}

	if *clearFlag {
		cfg.RefImage = ""
	} else {
		if fs.NArg() == 0 {
			fmt.Fprintln(a.Stderr, "wardrobe avatar set-ref: reference image path is required (or pass --clear)")
			return 2
		}
		resolved, err := avatar.ResolveRef(fs.Arg(0), avatar.Config{}, true)
		if err != nil {
			fmt.Fprintf(a.Stderr, "wardrobe avatar set-ref: %v\n", err)
			return 1
		}
		cfg.RefImage = resolved
	}

	if strings.TrimSpace(*modelFlag) != "" {
		cfg.Model = strings.TrimSpace(*modelFlag)
	}
	if strings.TrimSpace(*styleFlag) != "" {
		cfg.Style = strings.TrimSpace(*styleFlag)
	}

	if err := avatar.SaveConfig(st.Paths.AvatarConfig, cfg); err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar set-ref: %v\n", err)
		return 1
	}

	if *asJSON {
		enc := json.NewEncoder(a.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(cfg)
		return 0
	}
	if cfg.RefImage == "" {
		fmt.Fprintln(a.Stdout, "Cleared default reference avatar image")
	} else {
		fmt.Fprintf(a.Stdout, "Saved reference avatar -> %s\n", cfg.RefImage)
	}
	return 0
}

func (a *App) runAvatarStatus(args []string) int {
	fs := flag.NewFlagSet("avatar status", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	refFlag := fs.String("ref", "", "Reference 3D avatar image path (overrides saved default)")
	styleFlag := fs.String("style", "", "Optional style override")
	asJSON := fs.Bool("json", false, "Output as JSON")
	if err := parseFlagsAnyOrder(fs, args); err != nil {
		return 2
	}

	preset := "current"
	if fs.NArg() > 0 {
		preset = fs.Arg(0)
	}

	st, err := catalog.Open()
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar status: %v\n", err)
		return 1
	}
	cfg, err := avatar.LoadConfig(st.Paths.AvatarConfig)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar status: %v\n", err)
		return 1
	}
	refPath, err := avatar.ResolveRef(*refFlag, cfg, false)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar status: %v\n", err)
		return 1
	}
	outfit, err := st.LoadOutfit(preset)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar status: %v\n", err)
		return 1
	}
	resolved, err := st.ResolveOutfitItems(outfit)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar status: %v\n", err)
		return 1
	}

	style := avatar.EffectiveStyle(cfg, *styleFlag)
	key, refHash, err := avatar.CacheKey(refPath, resolved, style)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar status: %v\n", err)
		return 1
	}
	cachedPNG, meta, hit := avatar.Lookup(st.Paths.AvatarCacheDir, key)
	entries, _ := avatar.ListCache(st.Paths.AvatarCacheDir)

	status := map[string]any{
		"preset":            outfit.Name,
		"ref_image":         refPath,
		"ref_hash":          refHash,
		"style":             style,
		"model":             avatar.EffectiveModel(cfg, ""),
		"gemini_api_key":    avatar.ResolveAPIKey() != "",
		"cache_dir":         st.Paths.AvatarCacheDir,
		"cache_key":         key,
		"cached":            hit,
		"cached_png":        cachedPNG,
		"total_cached":      len(entries),
		"cached_entry_meta": meta,
	}

	if *asJSON {
		enc := json.NewEncoder(a.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(status)
		return 0
	}

	fmt.Fprintf(a.Stdout, "Preset:        %s\n", outfit.Name)
	if refPath != "" {
		fmt.Fprintf(a.Stdout, "Reference:     %s\n", refPath)
	} else {
		fmt.Fprintln(a.Stdout, "Reference:     (not set — run `wardrobe avatar set-ref <path.png>`)")
	}
	fmt.Fprintf(a.Stdout, "Cache Key:     %s\n", key)
	if hit {
		fmt.Fprintf(a.Stdout, "Cache State:   HIT (%s)\n", cachedPNG)
	} else {
		fmt.Fprintln(a.Stdout, "Cache State:   MISS (2D sprite fallback until generated or imported)")
	}
	apiState := "not set (subscription prompt/import workflow ready)"
	if avatar.ResolveAPIKey() != "" {
		apiState = "configured (official Gemini API ready)"
	}
	fmt.Fprintf(a.Stdout, "Gemini API:    %s\n", apiState)
	fmt.Fprintf(a.Stdout, "Cached Total:  %d (%s)\n", len(entries), st.Paths.AvatarCacheDir)
	return 0
}

func (a *App) runAvatarPrompt(args []string) int {
	fs := flag.NewFlagSet("avatar prompt", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	refFlag := fs.String("ref", "", "Reference 3D avatar image path (overrides saved default)")
	styleFlag := fs.String("style", "", "Optional 3D style hint")
	asJSON := fs.Bool("json", false, "Output structured JSON with prompt, ref_image, cache_key, and import_command")
	if err := parseFlagsAnyOrder(fs, args); err != nil {
		return 2
	}

	preset := "current"
	if fs.NArg() > 0 {
		preset = fs.Arg(0)
	}

	st, err := catalog.Open()
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar prompt: %v\n", err)
		return 1
	}
	cfg, err := avatar.LoadConfig(st.Paths.AvatarConfig)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar prompt: %v\n", err)
		return 1
	}
	refPath, err := avatar.ResolveRef(*refFlag, cfg, false)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar prompt: %v\n", err)
		return 1
	}
	outfit, err := st.LoadOutfit(preset)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar prompt: %v\n", err)
		return 1
	}
	resolved, err := st.ResolveOutfitItems(outfit)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar prompt: %v\n", err)
		return 1
	}

	style := avatar.EffectiveStyle(cfg, *styleFlag)
	key, _, err := avatar.CacheKey(refPath, resolved, style)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar prompt: %v\n", err)
		return 1
	}
	prompt := avatar.BuildPrompt(resolved, refPath, style)
	importCmd := fmt.Sprintf("wardrobe avatar import %s --file <generated.png>", outfit.Name)
	if *refFlag != "" {
		importCmd += fmt.Sprintf(" --ref %q", refPath)
	}

	if *asJSON {
		enc := json.NewEncoder(a.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(map[string]any{
			"preset":         outfit.Name,
			"ref_image":      refPath,
			"cache_key":      key,
			"prompt":         prompt,
			"import_command": importCmd,
		})
		return 0
	}

	if refPath != "" {
		fmt.Fprintf(a.Stdout, "Reference Image: %s\n", refPath)
	} else {
		fmt.Fprintln(a.Stdout, "Reference Image: (none — pass --ref <path.png> or run `wardrobe avatar set-ref <path.png>`)")
	}
	fmt.Fprintf(a.Stdout, "Preset:          %s (cache key: %s)\n", outfit.Name, key)
	fmt.Fprintln(a.Stdout, "--- PROMPT ---")
	fmt.Fprintln(a.Stdout, strings.TrimSpace(prompt))
	fmt.Fprintln(a.Stdout, "--- NEXT STEP ---")
	fmt.Fprintf(a.Stdout, "Generate this image in Gemini / Antigravity with the reference image attached, then run:\n  %s\n", importCmd)
	return 0
}

func (a *App) runAvatarImport(args []string) int {
	fs := flag.NewFlagSet("avatar import", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	fileFlag := fs.String("file", "", "Path to generated 3D avatar PNG/JPEG image (required)")
	fileShort := fs.String("f", "", "Alias for --file")
	refFlag := fs.String("ref", "", "Reference 3D avatar image path (overrides saved default)")
	styleFlag := fs.String("style", "", "Optional 3D style hint")
	asJSON := fs.Bool("json", false, "Output as JSON")
	if err := parseFlagsAnyOrder(fs, args); err != nil {
		return 2
	}

	srcFile := strings.TrimSpace(*fileFlag)
	if srcFile == "" {
		srcFile = strings.TrimSpace(*fileShort)
	}
	if srcFile == "" {
		fmt.Fprintln(a.Stderr, "wardrobe avatar import: --file <generated.png> is required")
		return 2
	}
	srcAbs, err := avatar.ExpandAbsPath(srcFile)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar import: %v\n", err)
		return 1
	}

	preset := "current"
	if fs.NArg() > 0 {
		preset = fs.Arg(0)
	}

	st, err := catalog.Open()
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar import: %v\n", err)
		return 1
	}
	cfg, err := avatar.LoadConfig(st.Paths.AvatarConfig)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar import: %v\n", err)
		return 1
	}
	refPath, err := avatar.ResolveRef(*refFlag, cfg, false)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar import: %v\n", err)
		return 1
	}
	outfit, err := st.LoadOutfit(preset)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar import: %v\n", err)
		return 1
	}
	resolved, err := st.ResolveOutfitItems(outfit)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar import: %v\n", err)
		return 1
	}

	style := avatar.EffectiveStyle(cfg, *styleFlag)
	key, refHash, err := avatar.CacheKey(refPath, resolved, style)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar import: %v\n", err)
		return 1
	}

	savedPath, err := avatar.ImportFile(st.Paths.AvatarCacheDir, key, srcAbs, avatar.CacheEntry{
		Preset:      outfit.Name,
		RefImage:    refPath,
		RefHash:     refHash,
		Source:      "import",
		Style:       style,
		OutfitSlots: outfit.Slots,
		Prompt:      avatar.BuildPrompt(resolved, refPath, style),
	})
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar import: %v\n", err)
		return 1
	}

	if *asJSON {
		_, meta, _ := avatar.Lookup(st.Paths.AvatarCacheDir, key)
		enc := json.NewEncoder(a.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(meta)
		return 0
	}
	fmt.Fprintf(a.Stdout, "Cached 3D avatar for %q [%s] -> %s\n", outfit.Name, key, savedPath)
	return 0
}

func (a *App) runAvatarGenerate(args []string) int {
	fs := flag.NewFlagSet("avatar generate", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	refFlag := fs.String("ref", "", "Reference 3D avatar image path (overrides saved default)")
	modelFlag := fs.String("model", "", "Official Gemini image model (default: gemini-2.5-flash-image)")
	styleFlag := fs.String("style", "", "Optional 3D style hint")
	force := fs.Bool("force", false, "Regenerate even if a cached 3D avatar already exists")
	asJSON := fs.Bool("json", false, "Output as JSON")
	if err := parseFlagsAnyOrder(fs, args); err != nil {
		return 2
	}

	preset := "current"
	if fs.NArg() > 0 {
		preset = fs.Arg(0)
	}

	st, err := catalog.Open()
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar generate: %v\n", err)
		return 1
	}
	cfg, err := avatar.LoadConfig(st.Paths.AvatarConfig)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar generate: %v\n", err)
		return 1
	}
	refPath, err := avatar.ResolveRef(*refFlag, cfg, false)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar generate: %v\n", err)
		return 1
	}
	outfit, err := st.LoadOutfit(preset)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar generate: %v\n", err)
		return 1
	}
	resolved, err := st.ResolveOutfitItems(outfit)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar generate: %v\n", err)
		return 1
	}

	style := avatar.EffectiveStyle(cfg, *styleFlag)
	modelName := avatar.EffectiveModel(cfg, *modelFlag)
	key, refHash, err := avatar.CacheKey(refPath, resolved, style)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar generate: %v\n", err)
		return 1
	}

	if !*force {
		if pngPath, meta, ok := avatar.Lookup(st.Paths.AvatarCacheDir, key); ok {
			if *asJSON {
				enc := json.NewEncoder(a.Stdout)
				enc.SetIndent("", "  ")
				_ = enc.Encode(meta)
				return 0
			}
			fmt.Fprintln(a.Stdout, pngPath)
			return 0
		}
	}

	client, err := avatar.NewGeminiClient("", modelName)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar generate: %v\n", err)
		return 1
	}

	prompt := avatar.BuildPrompt(resolved, refPath, style)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	imgBytes, err := client.Generate(ctx, prompt, refPath)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar generate: %v\n", err)
		return 1
	}

	savedPath, err := avatar.SaveImageBytes(st.Paths.AvatarCacheDir, key, imgBytes, avatar.CacheEntry{
		Preset:      outfit.Name,
		RefImage:    refPath,
		RefHash:     refHash,
		Source:      "gemini-api",
		Model:       modelName,
		Style:       style,
		OutfitSlots: outfit.Slots,
		Prompt:      prompt,
	})
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar generate: %v\n", err)
		return 1
	}

	if *asJSON {
		_, meta, _ := avatar.Lookup(st.Paths.AvatarCacheDir, key)
		enc := json.NewEncoder(a.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(meta)
		return 0
	}
	fmt.Fprintln(a.Stdout, savedPath)
	return 0
}

func (a *App) runAvatarCache(args []string) int {
	fs := flag.NewFlagSet("avatar cache", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	clearFlag := fs.Bool("clear", false, "Remove all cached 3D avatar PNGs and metadata")
	asJSON := fs.Bool("json", false, "Output as JSON")
	if err := parseFlagsAnyOrder(fs, args); err != nil {
		return 2
	}

	st, err := catalog.Open()
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar cache: %v\n", err)
		return 1
	}

	if *clearFlag {
		removed, err := avatar.ClearCache(st.Paths.AvatarCacheDir)
		if err != nil {
			fmt.Fprintf(a.Stderr, "wardrobe avatar cache: %v\n", err)
			return 1
		}
		if *asJSON {
			enc := json.NewEncoder(a.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(map[string]any{"removed": removed})
			return 0
		}
		fmt.Fprintf(a.Stdout, "Cleared %d cached avatar(s)\n", removed)
		return 0
	}

	entries, err := avatar.ListCache(st.Paths.AvatarCacheDir)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe avatar cache: %v\n", err)
		return 1
	}
	if *asJSON {
		enc := json.NewEncoder(a.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(entries)
		return 0
	}
	if len(entries) == 0 {
		fmt.Fprintf(a.Stdout, "No cached 3D avatars yet (%s)\n", st.Paths.AvatarCacheDir)
		return 0
	}
	for _, e := range entries {
		fmt.Fprintf(a.Stdout, "%-16s %-12s %-10s %dx%d  %s\n",
			e.Key, e.Preset, e.Source, e.Width, e.Height, e.PNGPath)
	}
	return 0
}
