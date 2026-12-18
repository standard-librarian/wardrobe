package sprite

import (
	"bytes"
	"image/png"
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
