package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/standard-librarian/wardrobe/internal/avatar"
	"github.com/standard-librarian/wardrobe/internal/catalog"
	"github.com/standard-librarian/wardrobe/internal/model"
	"github.com/standard-librarian/wardrobe/internal/sprite"
	"github.com/standard-librarian/wardrobe/internal/tui"
)

var (
	Version = "0.1.0"
	Commit  = "none"
	Date    = "unknown"
)

// App holds I/O streams for testability.
type App struct {
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
}

// DefaultApp returns an App wired to OS stdio.
func DefaultApp() *App {
	return &App{
		Stdin:  os.Stdin,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	}
}

// Run dispatches wardrobe CLI subcommands and returns an exit code.
func (a *App) Run(args []string) int {
	if len(args) == 0 {
		if isTerminal(a.Stdin) && isTerminal(a.Stdout) {
			return a.runTUI(nil)
		}
		a.printUsage()
		return 0
	}

	if strings.HasPrefix(args[0], "--ref") || args[0] == "-ref" {
		return a.runTUI(args)
	}

	switch args[0] {
	case "init":
		return a.runInit(args[1:])
	case "list", "ls":
		return a.runList(args[1:])
	case "add":
		return a.runAdd(args[1:])
	case "wear":
		return a.runWear(args[1:])
	case "show":
		return a.runShow(args[1:])
	case "export":
		return a.runExport(args[1:])
	case "avatar":
		return a.runAvatar(args[1:])
	case "tui", "pick", "studio":
		return a.runTUI(args[1:])
	case "version", "--version", "-v":
		return a.runVersion(args[1:])
	case "help", "--help", "-h":
		a.printUsage()
		return 0
	default:
		fmt.Fprintf(a.Stderr, "wardrobe: unknown command %q\n\n", args[0])
		a.printUsage()
		return 2
	}
}

func (a *App) printUsage() {
	fmt.Fprint(a.Stdout, `wardrobe - Interactive TUI & composable CLI for avatar outfits & sprites

Usage:
  wardrobe [command] [flags]

Commands:
  tui       Launch the interactive Bubble Tea outfit studio (default in a TTY; supports --ref)
  avatar    Manage 3D reference avatar, outfit prompts, cache imports, and official Gemini API generation
  wear      Compose an outfit from flags and optionally save as a named preset
  list      List catalog items (--slot <slot>) or saved presets (--outfits)
  add       Add a custom clothing, accessory, or style item to the catalog
  show      Show items in an outfit preset (default: current)
  export    Render and export an avatar PNG/SVG sprite or JSON manifest (uses cached 3D avatar if available)
  init      Initialize or reset starter catalog and presets in ~/.config/wardrobe
  version   Show version information

Examples:
  wardrobe --ref avatar.png                         # Launch TUI with 3D reference avatar
  wardrobe avatar set-ref /path/to/avatar.png
  wardrobe avatar prompt casual                     # Subscription-safe prompt for Gemini / Antigravity
  wardrobe avatar import casual --file gen.png      # Cache generated 3D avatar for casual preset
  wardrobe export casual                            # Prints ready PNG path for mapshot (3D if cached)
  geotrack export | mapshot render --avatar $(wardrobe export casual) -o walk.png
`)
}

func (a *App) runInit(args []string) int {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	force := fs.Bool("force", false, "Overwrite existing catalog and default presets")
	asJSON := fs.Bool("json", false, "Output as JSON")
	if err := parseFlagsAnyOrder(fs, args); err != nil {
		return 2
	}

	st, err := catalog.Open()
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe init: %v\n", err)
		return 1
	}
	if *force {
		if err := st.EnsureInitialized(true); err != nil {
			fmt.Fprintf(a.Stderr, "wardrobe init: %v\n", err)
			return 1
		}
	}

	if *asJSON {
		enc := json.NewEncoder(a.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(map[string]any{
			"config_dir":  st.Paths.Root,
			"items_file":  st.Paths.ItemsFile,
			"outfits_dir": st.Paths.OutfitsDir,
			"exports_dir": st.Paths.ExportsDir,
		})
		return 0
	}
	fmt.Fprintf(a.Stdout, "Initialized wardrobe at %s\n", st.Paths.Root)
	return 0
}

func (a *App) runList(args []string) int {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	slotFilter := fs.String("slot", "", "Filter items by slot: top, bottom, shoes, accessory, hair, base, background")
	outfitsOnly := fs.Bool("outfits", false, "List saved outfit presets instead of catalog items")
	asJSON := fs.Bool("json", false, "Output as JSON")
	if err := parseFlagsAnyOrder(fs, args); err != nil {
		return 2
	}

	st, err := catalog.Open()
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe list: %v\n", err)
		return 1
	}

	if *outfitsOnly {
		outfits, err := st.ListOutfits()
		if err != nil {
			fmt.Fprintf(a.Stderr, "wardrobe list: %v\n", err)
			return 1
		}
		if *asJSON {
			enc := json.NewEncoder(a.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(outfits)
			return 0
		}
		for _, o := range outfits {
			fmt.Fprintf(a.Stdout, "%-16s top=%-18s bottom=%-18s acc=%s\n",
				o.Name, o.Slots[model.SlotTop], o.Slots[model.SlotBottom], o.Slots[model.SlotAccessory])
		}
		return 0
	}

	var items []model.Item
	if *slotFilter != "" {
		slot := model.Slot(strings.ToLower(strings.TrimSpace(*slotFilter)))
		if !model.ValidSlot(slot) {
			fmt.Fprintf(a.Stderr, "wardrobe list: invalid slot %q\n", *slotFilter)
			return 2
		}
		items, err = st.ItemsBySlot(slot)
	} else {
		items, err = st.LoadItems()
	}
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe list: %v\n", err)
		return 1
	}

	if *asJSON {
		enc := json.NewEncoder(a.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(items)
		return 0
	}

	for _, it := range items {
		fmt.Fprintf(a.Stdout, "%-11s %-20s %-22s %-8s %s\n", it.Slot, it.ID, it.Name, it.Color, it.Style)
	}
	return 0
}

func (a *App) runAdd(args []string) int {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	slotStr := fs.String("slot", "", "Slot: top, bottom, shoes, accessory, hair, base, background")
	id := fs.String("id", "", "Unique item ID (e.g. linen-shirt)")
	name := fs.String("name", "", "Display name")
	style := fs.String("style", "", "Visual style hint (e.g. hoodie, tee, jacket, cap, sunglasses)")
	colorHex := fs.String("color", "#38BDF8", "Primary hex color (#RRGGBB)")
	accentHex := fs.String("accent", "#0F172A", "Accent hex color (#RRGGBB)")
	imagePath := fs.String("image", "", "Optional custom PNG/JPEG overlay file path")
	tagsRaw := fs.String("tags", "", "Comma-separated tags")
	asJSON := fs.Bool("json", false, "Output as JSON")
	if err := parseFlagsAnyOrder(fs, args); err != nil {
		return 2
	}

	slot := model.Slot(strings.ToLower(strings.TrimSpace(*slotStr)))
	if !model.ValidSlot(slot) || strings.TrimSpace(*id) == "" {
		fmt.Fprintln(a.Stderr, "wardrobe add: valid --slot and --id are required")
		return 2
	}
	displayName := strings.TrimSpace(*name)
	if displayName == "" {
		displayName = *id
	}
	var tags []string
	if strings.TrimSpace(*tagsRaw) != "" {
		for _, t := range strings.Split(*tagsRaw, ",") {
			if s := strings.TrimSpace(t); s != "" {
				tags = append(tags, s)
			}
		}
	}

	st, err := catalog.Open()
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe add: %v\n", err)
		return 1
	}
	item := model.Item{
		ID:     strings.TrimSpace(*id),
		Slot:   slot,
		Name:   displayName,
		Style:  strings.TrimSpace(*style),
		Color:  strings.TrimSpace(*colorHex),
		Accent: strings.TrimSpace(*accentHex),
		Image:  strings.TrimSpace(*imagePath),
		Tags:   tags,
	}
	if err := st.UpsertItem(item); err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe add: %v\n", err)
		return 1
	}

	if *asJSON {
		enc := json.NewEncoder(a.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(item)
		return 0
	}
	fmt.Fprintf(a.Stdout, "Added %s item %q (%s)\n", item.Slot, item.ID, item.Name)
	return 0
}

func (a *App) runWear(args []string) int {
	fs := flag.NewFlagSet("wear", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	fromPreset := fs.String("from", "", "Start from an existing preset instead of current outfit")
	base := fs.String("base", "", "Base/skin item ID")
	hair := fs.String("hair", "", "Hair item ID")
	top := fs.String("top", "", "Top item ID")
	bottom := fs.String("bottom", "", "Bottom item ID")
	shoes := fs.String("shoes", "", "Shoes item ID")
	accessory := fs.String("accessory", "", "Accessory item ID")
	bg := fs.String("bg", "", "Background item ID")
	background := fs.String("background", "", "Alias for --bg")
	saveName := fs.String("save", "", "Save composed outfit as a named preset")
	asJSON := fs.Bool("json", false, "Output as JSON")
	if err := parseFlagsAnyOrder(fs, args); err != nil {
		return 2
	}

	st, err := catalog.Open()
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe wear: %v\n", err)
		return 1
	}

	outfit, err := st.LoadOutfit(*fromPreset)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe wear: %v\n", err)
		return 1
	}

	bgVal := *bg
	if bgVal == "" {
		bgVal = *background
	}
	updates := map[model.Slot]string{
		model.SlotBase:       *base,
		model.SlotHair:       *hair,
		model.SlotTop:        *top,
		model.SlotBottom:     *bottom,
		model.SlotShoes:      *shoes,
		model.SlotAccessory:  *accessory,
		model.SlotBackground: bgVal,
	}

	for slot, val := range updates {
		if strings.TrimSpace(val) == "" {
			continue
		}
		item, ok, err := st.FindItem(slot, val)
		if err != nil {
			fmt.Fprintf(a.Stderr, "wardrobe wear: %v\n", err)
			return 1
		}
		if !ok {
			fmt.Fprintf(a.Stderr, "wardrobe wear: unknown %s item %q (run `wardrobe list --slot %s`)\n", slot, val, slot)
			return 2
		}
		outfit.Slots[slot] = item.ID
	}

	if err := st.SaveCurrent(*outfit); err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe wear: %v\n", err)
		return 1
	}

	savedPreset := ""
	if strings.TrimSpace(*saveName) != "" {
		toSave := *outfit
		toSave.Name = *saveName
		if err := st.SaveOutfit(toSave); err != nil {
			fmt.Fprintf(a.Stderr, "wardrobe wear: %v\n", err)
			return 1
		}
		savedPreset = toSave.Name
	}

	if *asJSON {
		enc := json.NewEncoder(a.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(map[string]any{
			"preset": savedPreset,
			"outfit": outfit,
		})
		return 0
	}

	if savedPreset != "" {
		fmt.Fprintf(a.Stdout, "Equipped and saved preset %q\n", savedPreset)
	} else {
		fmt.Fprintln(a.Stdout, "Updated current outfit")
	}
	return 0
}

func (a *App) runShow(args []string) int {
	fs := flag.NewFlagSet("show", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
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
		fmt.Fprintf(a.Stderr, "wardrobe show: %v\n", err)
		return 1
	}
	outfit, err := st.LoadOutfit(preset)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe show: %v\n", err)
		return 1
	}
	resolved, err := st.ResolveOutfitItems(outfit)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe show: %v\n", err)
		return 1
	}

	if *asJSON {
		enc := json.NewEncoder(a.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(map[string]any{
			"outfit": outfit,
			"items":  resolved,
		})
		return 0
	}

	fmt.Fprintf(a.Stdout, "Outfit: %s\n", outfit.Name)
	for _, slot := range model.AllSlots {
		it := resolved[slot]
		fmt.Fprintf(a.Stdout, "  %-11s %s (%s, %s)\n", slot, it.Name, it.ID, it.Color)
	}
	return 0
}

func (a *App) runExport(args []string) int {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	outPath := fs.String("out", "", "Output file path (default ~/.config/wardrobe/exports/<preset>.<ext>)")
	outShort := fs.String("o", "", "Alias for --out")
	format := fs.String("format", "png", "Export format: png, svg, manifest")
	size := fs.Int("size", 256, "Sprite width/height in pixels")
	refFlag := fs.String("ref", "", "Reference 3D avatar image path (overrides saved default)")
	generate := fs.Bool("generate", false, "Generate 3D avatar via official Gemini API (GEMINI_API_KEY) if not cached")
	noCache := fs.Bool("no-cache", false, "Bypass cached 3D avatar and force built-in 2D sprite renderer")
	modelFlag := fs.String("model", "", "Official Gemini image model override when --generate is set")
	asJSON := fs.Bool("json", false, "Emit full JSON manifest to stdout (still writes sprite image)")
	if err := parseFlagsAnyOrder(fs, args); err != nil {
		return 2
	}

	preset := "current"
	if fs.NArg() > 0 {
		preset = fs.Arg(0)
	}

	st, err := catalog.Open()
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe export: %v\n", err)
		return 1
	}
	outfit, err := st.LoadOutfit(preset)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe export: %v\n", err)
		return 1
	}
	resolved, err := st.ResolveOutfitItems(outfit)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe export: %v\n", err)
		return 1
	}

	fmtLower := strings.ToLower(strings.TrimSpace(*format))
	dest := *outPath
	if dest == "" {
		dest = *outShort
	}

	imgFormat := "png"
	if fmtLower == "svg" {
		imgFormat = "svg"
	}

	var imagePath string
	if dest != "" && fmtLower != "manifest" {
		imagePath = dest
	} else {
		imagePath = filepath.Join(st.Paths.ExportsDir, fmt.Sprintf("%s.%s", outfit.Name, imgFormat))
	}

	if err := os.MkdirAll(filepath.Dir(imagePath), 0o755); err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe export: %v\n", err)
		return 1
	}

	avatarCfg, _ := avatar.LoadConfig(st.Paths.AvatarConfig)
	refPath, err := avatar.ResolveRef(*refFlag, avatarCfg, false)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe export: %v\n", err)
		return 1
	}

	avatarSource := "sprite"
	cacheKey := ""
	cachedPNG := ""

	if imgFormat == "png" && !*noCache {
		style := avatar.EffectiveStyle(avatarCfg, "")
		key, refHash, keyErr := avatar.CacheKey(refPath, resolved, style)
		if keyErr == nil {
			cacheKey = key
			if pngPath, _, ok := avatar.Lookup(st.Paths.AvatarCacheDir, key); ok {
				cachedPNG = pngPath
				avatarSource = "cache"
			} else if *generate {
				modelName := avatar.EffectiveModel(avatarCfg, *modelFlag)
				client, clientErr := avatar.NewGeminiClient("", modelName)
				if clientErr != nil {
					fmt.Fprintf(a.Stderr, "wardrobe export: %v\n", clientErr)
					return 1
				}
				prompt := avatar.BuildPrompt(resolved, refPath, style)
				ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
				imgBytes, genErr := client.Generate(ctx, prompt, refPath)
				cancel()
				if genErr != nil {
					fmt.Fprintf(a.Stderr, "wardrobe export: %v\n", genErr)
					return 1
				}
				savedPath, saveErr := avatar.SaveImageBytes(st.Paths.AvatarCacheDir, key, imgBytes, avatar.CacheEntry{
					Preset:      outfit.Name,
					RefImage:    refPath,
					RefHash:     refHash,
					Source:      "gemini-api",
					Model:       modelName,
					Style:       style,
					OutfitSlots: outfit.Slots,
					Prompt:      prompt,
				})
				if saveErr != nil {
					fmt.Fprintf(a.Stderr, "wardrobe export: %v\n", saveErr)
					return 1
				}
				cachedPNG = savedPath
				avatarSource = "gemini-api"
			}
		}
	}

	fh, err := os.Create(imagePath)
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe export: create %s: %v\n", imagePath, err)
		return 1
	}
	if imgFormat == "svg" {
		err = sprite.RenderSVG(fh, resolved, *size)
	} else if cachedPNG != "" {
		err = sprite.RenderCachedAvatarPNG(fh, cachedPNG, *size)
	} else {
		err = sprite.RenderPNG(fh, resolved, *size)
	}
	_ = fh.Close()
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe export: render %s: %v\n", imgFormat, err)
		return 1
	}

	absImagePath, err := filepath.Abs(imagePath)
	if err != nil {
		absImagePath = imagePath
	}

	manifest := model.Manifest{
		Version:        "1",
		Preset:         outfit.Name,
		ImagePath:      absImagePath,
		Format:         imgFormat,
		Size:           *size,
		AvatarSource:   avatarSource,
		AvatarCacheKey: cacheKey,
		RefImage:       refPath,
		Outfit:         *outfit,
		Items:          resolved,
		ExportedAt:     time.Now().UTC(),
	}

	// Write companion manifest file when exporting with --format manifest and -o
	if fmtLower == "manifest" && dest != "" {
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			fmt.Fprintf(a.Stderr, "wardrobe export: %v\n", err)
			return 1
		}
		raw, _ := json.MarshalIndent(manifest, "", "  ")
		raw = append(raw, '\n')
		if err := os.WriteFile(dest, raw, 0o644); err != nil {
			fmt.Fprintf(a.Stderr, "wardrobe export: write manifest: %v\n", err)
			return 1
		}
		absDest, err := filepath.Abs(dest)
		if err != nil {
			absDest = dest
		}
		if *asJSON {
			enc := json.NewEncoder(a.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(manifest)
			return 0
		}
		fmt.Fprintln(a.Stdout, absDest)
		return 0
	}

	if *asJSON || fmtLower == "manifest" {
		enc := json.NewEncoder(a.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(manifest)
		return 0
	}

	// Unix composable default: print ONLY the exported sprite path so
	// `mapshot render --avatar $(wardrobe export casual)` works cleanly!
	fmt.Fprintln(a.Stdout, absImagePath)
	return 0
}

func (a *App) runTUI(args []string) int {
	fs := flag.NewFlagSet("tui", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	refFlag := fs.String("ref", "", "Reference 3D avatar image path for this TUI session")
	if err := parseFlagsAnyOrder(fs, args); err != nil {
		return 2
	}

	st, err := catalog.Open()
	if err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe tui: %v\n", err)
		return 1
	}
	var opts []tui.Option
	if strings.TrimSpace(*refFlag) != "" {
		resolved, err := avatar.ResolveRef(*refFlag, avatar.Config{}, true)
		if err != nil {
			fmt.Fprintf(a.Stderr, "wardrobe tui: %v\n", err)
			return 1
		}
		opts = append(opts, tui.WithRef(resolved))
	}
	if err := tui.Run(st, opts...); err != nil {
		fmt.Fprintf(a.Stderr, "wardrobe tui: %v\n", err)
		return 1
	}
	return 0
}

func (a *App) runVersion(args []string) int {
	fs := flag.NewFlagSet("version", flag.ContinueOnError)
	fs.SetOutput(a.Stderr)
	asJSON := fs.Bool("json", false, "Output as JSON")
	_ = parseFlagsAnyOrder(fs, args)
	if *asJSON {
		enc := json.NewEncoder(a.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(map[string]string{
			"name":    "wardrobe",
			"version": Version,
			"commit":  Commit,
			"date":    Date,
		})
		return 0
	}
	fmt.Fprintf(a.Stdout, "wardrobe %s (commit %s, built %s)\n", Version, Commit, Date)
	return 0
}

func isTerminal(r any) bool {
	f, ok := r.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}

func parseFlagsAnyOrder(fs *flag.FlagSet, args []string) error {
	boolFlags := map[string]bool{}
	fs.VisitAll(func(f *flag.Flag) {
		if bf, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && bf.IsBoolFlag() {
			boolFlags[f.Name] = true
		}
	})
	var flagsPart, posPart []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			posPart = append(posPart, args[i+1:]...)
			break
		}
		if strings.HasPrefix(arg, "-") && arg != "-" {
			flagsPart = append(flagsPart, arg)
			if !strings.Contains(arg, "=") {
				name := strings.TrimLeft(arg, "-")
				if !boolFlags[name] && i+1 < len(args) {
					i++
					flagsPart = append(flagsPart, args[i])
				}
			}
		} else {
			posPart = append(posPart, arg)
		}
	}
	return fs.Parse(append(flagsPart, posPart...))
}
