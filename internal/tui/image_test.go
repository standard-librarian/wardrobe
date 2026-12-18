package tui

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestFitAspectPixelsPreservesProportions(t *testing.T) {
	// Square 1024x1024 inside 28 cols x 14 rows (28x28 px) -> 28x28 (true 1:1)
	w, h := fitAspectPixels(1024, 1024, 28, 28)
	if w != 28 || h != 28 {
		t.Fatalf("square 1024x1024 expected 28x28, got %dx%d", w, h)
	}

	// Portrait 512x1024 inside 28x28 -> 14x28 (1:2 preserved, not stretched)
	w, h = fitAspectPixels(512, 1024, 28, 28)
	if w != 14 || h != 28 {
		t.Fatalf("portrait 512x1024 expected 14x28, got %dx%d", w, h)
	}

	// Landscape 1024x512 inside 28x28 -> 28x14 (2:1 preserved, not squashed)
	w, h = fitAspectPixels(1024, 512, 28, 28)
	if w != 28 || h != 14 {
		t.Fatalf("landscape 1024x512 expected 28x14, got %dx%d", w, h)
	}
}

func TestRenderHalfBlockOutput(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 56, G: 189, B: 248, A: 255})
		}
	}

	rendered := RenderHalfBlock(img, 20, 10)
	lines := strings.Split(rendered, "\n")
	if len(lines) != 10 {
		t.Fatalf("expected 10 rows for 20x10 square half-block render, got %d", len(lines))
	}
	if !strings.Contains(lines[0], "▀") || !strings.Contains(lines[0], "\x1b[38;2;56;189;248m") {
		t.Fatalf("expected truecolor half-block ANSI output, got %q", lines[0])
	}
	if !strings.HasSuffix(lines[0], "\x1b[0m") {
		t.Fatalf("expected ANSI reset at end of line")
	}
}
