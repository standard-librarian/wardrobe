package sprite

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/standard-librarian/wardrobe/internal/catalog"
	"github.com/standard-librarian/wardrobe/internal/model"
)

func TestRenderPNGAndSVG(t *testing.T) {
	items := map[model.Slot]model.Item{}
	for _, it := range catalog.DefaultItems() {
		if _, exists := items[it.Slot]; !exists {
			items[it.Slot] = it
		}
	}

	var pngBuf bytes.Buffer
	if err := RenderPNG(&pngBuf, items, 256); err != nil {
		t.Fatalf("RenderPNG failed: %v", err)
	}
	img, err := png.Decode(&pngBuf)
	if err != nil {
		t.Fatalf("invalid PNG output: %v", err)
	}
	if img.Bounds().Dx() != 256 || img.Bounds().Dy() != 256 {
		t.Fatalf("expected 256x256, got %v", img.Bounds())
	}

	var svgBuf bytes.Buffer
	if err := RenderSVG(&svgBuf, items, 256); err != nil {
		t.Fatalf("RenderSVG failed: %v", err)
	}
	if !strings.Contains(svgBuf.String(), "<svg") {
		t.Fatalf("expected valid svg output")
	}
}

func TestRenderCachedAvatarPNGPreservesAspectRatio(t *testing.T) {
	tmp := t.TempDir()
	srcPath := filepath.Join(tmp, "wide.png")

	// 200x100 solid crimson rectangle
	src := image.NewRGBA(image.Rect(0, 0, 200, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 200; x++ {
			src.SetRGBA(x, y, color.RGBA{R: 220, G: 38, B: 38, A: 255})
		}
	}
	fh, err := os.Create(srcPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(fh, src); err != nil {
		t.Fatal(err)
	}
	_ = fh.Close()

	var out bytes.Buffer
	if err := RenderCachedAvatarPNG(&out, srcPath, 100); err != nil {
		t.Fatalf("RenderCachedAvatarPNG failed: %v", err)
	}
	got, err := png.Decode(&out)
	if err != nil {
		t.Fatalf("decode resized png: %v", err)
	}
	if got.Bounds().Dx() != 100 || got.Bounds().Dy() != 100 {
		t.Fatalf("expected 100x100 square output, got %v", got.Bounds())
	}
	// Center pixel should be crimson; top padding row (y=0) should be transparent (aspect preserved, not stretched)
	r, g, b, a := got.At(50, 50).RGBA()
	if r>>8 < 200 || g>>8 > 50 || b>>8 > 50 || a>>8 != 255 {
		t.Fatalf("expected crimson center pixel, got rgba(%d,%d,%d,%d)", r>>8, g>>8, b>>8, a>>8)
	}
	_, _, _, topA := got.At(50, 5).RGBA()
	if topA != 0 {
		t.Fatalf("expected letterboxed transparent margin to preserve aspect ratio, got alpha=%d", topA>>8)
	}
}
