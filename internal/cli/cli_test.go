package cli

import (
	"bytes"
	"encoding/json"
	"image/png"
	"os"
	"strings"
	"testing"

	"github.com/standard-librarian/wardrobe/internal/model"
)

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
	if manifest.Preset != "summer-walk" || manifest.Items[model.SlotTop].ID != "linen-sand" {
		t.Fatalf("unexpected manifest: %+v", manifest)
	}
}
