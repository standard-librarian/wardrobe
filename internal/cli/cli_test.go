package cli

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/standard-librarian/wardrobe/internal/model"
)

func writeSolidPNG(t *testing.T, path string, w, h int, c color.RGBA) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	fh, err := os.Create(path)
	if err != nil {
		t.Fatalf("create png %s: %v", path, err)
	}
	if err := png.Encode(fh, img); err != nil {
		_ = fh.Close()
		t.Fatalf("encode png %s: %v", path, err)
	}
	_ = fh.Close()
}

func TestCLIWearSaveAndExport(t *testing.T) {
	t.Setenv("WARDROBE_CONFIG_DIR", t.TempDir())

	var out, errBuf bytes.Buffer
	app := &App{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errBuf}

	// Add custom item
	if code := app.Run([]string{"add", "--slot", "top", "--id", "linen-sand", "--name", "Sand Linen Shirt", "--style", "tee", "--color", "#E6D5B8", "--accent", "#B08968"}); code != 0 {
		t.Fatalf("add failed (%d): %s", code, errBuf.String())
	}

	// Wear custom item & save preset
	out.Reset()
	errBuf.Reset()
	if code := app.Run([]string{"wear", "--top", "linen-sand", "--accessory", "cap-black", "--save", "summer-walk"}); code != 0 {
		t.Fatalf("wear failed (%d): %s", code, errBuf.String())
	}

	// Export PNG (prints path to stdout for shell substitution)
	out.Reset()
	errBuf.Reset()
	if code := app.Run([]string{"export", "summer-walk"}); code != 0 {
		t.Fatalf("export png failed (%d): %s", code, errBuf.String())
	}
	pngPath := strings.TrimSpace(out.String())
	fh, err := os.Open(pngPath)
	if err != nil {
		t.Fatalf("exported PNG missing at %q: %v", pngPath, err)
	}
	img, err := png.Decode(fh)
	_ = fh.Close()
	if err != nil || img.Bounds().Dx() != 256 {
		t.Fatalf("invalid exported PNG: err=%v bounds=%v", err, img.Bounds())
	}

	// Export JSON manifest
	out.Reset()
	errBuf.Reset()
	if code := app.Run([]string{"export", "summer-walk", "--json"}); code != 0 {
		t.Fatalf("export json failed (%d): %s", code, errBuf.String())
	}
	var manifest model.Manifest
	if err := json.Unmarshal(out.Bytes(), &manifest); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	if manifest.Preset != "summer-walk" || manifest.Items[model.SlotTop].ID != "linen-sand" || manifest.AvatarSource != "sprite" {
		t.Fatalf("unexpected manifest: %+v", manifest)
	}
}

func TestCLIAvatarRefPromptImportAndCachedExport(t *testing.T) {
	t.Setenv("WARDROBE_CONFIG_DIR", t.TempDir())
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("GOOGLE_API_KEY", "")

	work := t.TempDir()
	refPNG := filepath.Join(work, "reference_avatar.png")
	genPNG := filepath.Join(work, "generated_casual.png")
	writeSolidPNG(t, refPNG, 128, 128, color.RGBA{R: 30, G: 64, B: 175, A: 255})
	writeSolidPNG(t, genPNG, 512, 512, color.RGBA{R: 16, G: 185, B: 129, A: 255})

	var out, errBuf bytes.Buffer
	app := &App{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errBuf}

	// 1. Set default reference image
	if code := app.Run([]string{"avatar", "set-ref", refPNG}); code != 0 {
		t.Fatalf("avatar set-ref failed (%d): %s", code, errBuf.String())
	}

	// 2. Output subscription-safe prompt JSON
	out.Reset()
	errBuf.Reset()
	if code := app.Run([]string{"avatar", "prompt", "casual", "--json"}); code != 0 {
		t.Fatalf("avatar prompt failed (%d): %s", code, errBuf.String())
	}
	var promptOut map[string]any
	if err := json.Unmarshal(out.Bytes(), &promptOut); err != nil {
		t.Fatalf("decode prompt json: %v", err)
	}
	if promptOut["ref_image"] != refPNG || !strings.Contains(promptOut["prompt"].(string), "Navy Hoodie") {
		t.Fatalf("unexpected prompt output: %+v", promptOut)
	}

	// 3. Import generated 3D avatar into cache
	out.Reset()
	errBuf.Reset()
	if code := app.Run([]string{"avatar", "import", "casual", "--file", genPNG}); code != 0 {
		t.Fatalf("avatar import failed (%d): %s", code, errBuf.String())
	}

	// 4. Verify status reports cache HIT
	out.Reset()
	errBuf.Reset()
	if code := app.Run([]string{"avatar", "status", "casual", "--json"}); code != 0 {
		t.Fatalf("avatar status failed (%d): %s", code, errBuf.String())
	}
	var statusOut map[string]any
	if err := json.Unmarshal(out.Bytes(), &statusOut); err != nil {
		t.Fatalf("decode status json: %v", err)
	}
	if statusOut["cached"] != true {
		t.Fatalf("expected cache hit, got: %+v", statusOut)
	}

	// 5. Export casual preset -> automatically uses cached 3D avatar!
	out.Reset()
	errBuf.Reset()
	if code := app.Run([]string{"export", "casual", "--json", "--size", "128"}); code != 0 {
		t.Fatalf("export cached avatar failed (%d): %s", code, errBuf.String())
	}
	var manifest model.Manifest
	if err := json.Unmarshal(out.Bytes(), &manifest); err != nil {
		t.Fatalf("decode export manifest: %v", err)
	}
	if manifest.AvatarSource != "cache" || manifest.RefImage != refPNG || manifest.AvatarCacheKey == "" {
		t.Fatalf("expected cached avatar manifest, got: %+v", manifest)
	}
	fh, err := os.Open(manifest.ImagePath)
	if err != nil {
		t.Fatalf("open exported png: %v", err)
	}
	exportedImg, err := png.Decode(fh)
	_ = fh.Close()
	if err != nil || exportedImg.Bounds().Dx() != 128 {
		t.Fatalf("expected 128x128 exported png, err=%v bounds=%v", err, exportedImg.Bounds())
	}
	r, g, b, _ := exportedImg.At(64, 64).RGBA()
	if r>>8 != 16 || g>>8 != 185 || b>>8 != 129 {
		t.Fatalf("expected emerald pixel from imported 3D avatar, got rgb(%d,%d,%d)", r>>8, g>>8, b>>8)
	}

	// 6. Export with --no-cache forces 2D fallback
	out.Reset()
	errBuf.Reset()
	if code := app.Run([]string{"export", "casual", "--no-cache", "--json"}); code != 0 {
		t.Fatalf("export --no-cache failed (%d): %s", code, errBuf.String())
	}
	var fallbackManifest model.Manifest
	if err := json.Unmarshal(out.Bytes(), &fallbackManifest); err != nil {
		t.Fatalf("decode fallback manifest: %v", err)
	}
	if fallbackManifest.AvatarSource != "sprite" {
		t.Fatalf("expected sprite fallback with --no-cache, got %q", fallbackManifest.AvatarSource)
	}

	// 7. avatar generate without GEMINI_API_KEY fails cleanly with compliance hint
	out.Reset()
	errBuf.Reset()
	if code := app.Run([]string{"avatar", "generate", "runner"}); code == 0 {
		t.Fatalf("expected avatar generate without GEMINI_API_KEY to fail")
	}
	if !strings.Contains(errBuf.String(), "GEMINI_API_KEY") || !strings.Contains(errBuf.String(), "wardrobe avatar prompt") {
		t.Fatalf("expected clear compliance message, got: %s", errBuf.String())
	}

	// 8. avatar cache list & clear
	out.Reset()
	errBuf.Reset()
	if code := app.Run([]string{"avatar", "cache", "--clear", "--json"}); code != 0 {
		t.Fatalf("avatar cache --clear failed (%d): %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), `"removed": 1`) {
		t.Fatalf("expected removed: 1, got: %s", out.String())
	}
}
