package tui

import (
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"strings"
)

// RenderHalfBlock renders any image.Image into a true-color ANSI string using Unicode
// upper half-blocks (▀). Each terminal cell displays 1 horizontal x 2 vertical pixels,
// matching the ~1:2 monospace cell aspect ratio so square 3D avatars display at true 1:1
// proportions without squashing.
func RenderHalfBlock(img image.Image, maxCols, maxRows int) string {
	if img == nil || maxCols <= 0 || maxRows <= 0 {
		return ""
	}
	sb := img.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw <= 0 || sh <= 0 {
		return ""
	}

	pxW, pxH := fitAspectPixels(sw, sh, maxCols, maxRows*2)
	rows := (pxH + 1) / 2
	bg := color.RGBA{R: 15, G: 23, B: 42, A: 255} // #0F172A slate canvas

	grid := make([][]color.RGBA, pxH)
	for y := 0; y < pxH; y++ {
		grid[y] = make([]color.RGBA, pxW)
		sy0 := float64(y) * float64(sh) / float64(pxH)
		sy1 := float64(y+1) * float64(sh) / float64(pxH)
		for x := 0; x < pxW; x++ {
			sx0 := float64(x) * float64(sw) / float64(pxW)
			sx1 := float64(x+1) * float64(sw) / float64(pxW)
			grid[y][x] = compositeOver(sampleBoxRGB(img, sb, sx0, sy0, sx1, sy1), bg)
		}
	}

	var out strings.Builder
	for r := 0; r < rows; r++ {
		topY := r * 2
		botY := topY + 1
		var prevTop, prevBot color.RGBA
		hasPrev := false
		for x := 0; x < pxW; x++ {
			topC := grid[topY][x]
			botC := bg
			if botY < pxH {
				botC = grid[botY][x]
			}
			if !hasPrev || topC != prevTop || botC != prevBot {
				fmt.Fprintf(&out, "\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm",
					topC.R, topC.G, topC.B,
					botC.R, botC.G, botC.B,
				)
				prevTop = topC
				prevBot = botC
				hasPrev = true
			}
			out.WriteString("▀")
		}
		out.WriteString("\x1b[0m")
		if r < rows-1 {
			out.WriteByte('\n')
		}
	}
	return out.String()
}

// fitAspectPixels computes target (pxW, pxH) fitting within (maxPxW, maxPxH) while
// preserving the exact sw/sh aspect ratio.
func fitAspectPixels(sw, sh, maxPxW, maxPxH int) (int, int) {
	scale := math.Min(float64(maxPxW)/float64(sw), float64(maxPxH)/float64(sh))
	w := int(math.Round(float64(sw) * scale))
	h := int(math.Round(float64(sh) * scale))
	if w < 1 {
		w = 1
	}
	if h < 2 {
		h = 2
	}
	if w > maxPxW {
		w = maxPxW
	}
	if h > maxPxH {
		h = maxPxH
	}
	// Keep even pixel height when possible so every terminal row pairs two full pixels.
	if h%2 != 0 {
		if h+1 <= maxPxH {
			h++
		} else if h-1 >= 2 {
			h--
		}
	}
	return w, h
}

func sampleBoxRGB(src image.Image, sb image.Rectangle, x0, y0, x1, y1 float64) color.RGBA {
	ix0 := int(math.Floor(x0))
	iy0 := int(math.Floor(y0))
	ix1 := int(math.Ceil(x1))
	iy1 := int(math.Ceil(y1))
	if ix0 < 0 {
		ix0 = 0
	}
	if iy0 < 0 {
		iy0 = 0
	}
	if ix1 > sb.Dx() {
		ix1 = sb.Dx()
	}
	if iy1 > sb.Dy() {
		iy1 = sb.Dy()
	}
	if ix1 <= ix0 {
		ix1 = ix0 + 1
		if ix1 > sb.Dx() {
			ix0 = sb.Dx() - 1
			ix1 = sb.Dx()
		}
	}
	if iy1 <= iy0 {
		iy1 = iy0 + 1
		if iy1 > sb.Dy() {
			iy0 = sb.Dy() - 1
			iy1 = sb.Dy()
		}
	}

	var sumR, sumG, sumB, sumA, totalW float64
	for py := iy0; py < iy1; py++ {
		wy := math.Min(float64(py+1), y1) - math.Max(float64(py), y0)
		if wy <= 0 {
			wy = 1
		}
		for px := ix0; px < ix1; px++ {
			wx := math.Min(float64(px+1), x1) - math.Max(float64(px), x0)
			if wx <= 0 {
				wx = 1
			}
			w := wx * wy
			r, g, b, a := src.At(sb.Min.X+px, sb.Min.Y+py).RGBA()
			sumR += float64(r>>8) * w
			sumG += float64(g>>8) * w
			sumB += float64(b>>8) * w
			sumA += float64(a>>8) * w
			totalW += w
		}
	}
	if totalW <= 0 {
		return color.RGBA{}
	}
	return color.RGBA{
		R: clampByte(sumR / totalW),
		G: clampByte(sumG / totalW),
		B: clampByte(sumB / totalW),
		A: clampByte(sumA / totalW),
	}
}

func compositeOver(fg, bg color.RGBA) color.RGBA {
	if fg.A == 255 {
		return fg
	}
	a := float64(fg.A) / 255.0
	return color.RGBA{
		R: clampByte(float64(fg.R)*a + float64(bg.R)*(1-a)),
		G: clampByte(float64(fg.G)*a + float64(bg.G)*(1-a)),
		B: clampByte(float64(fg.B)*a + float64(bg.B)*(1-a)),
		A: 255,
	}
}

func clampByte(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(math.Round(v))
}

// LoadImageFile decodes a PNG, JPEG, or GIF file from disk.
func LoadImageFile(path string) (image.Image, error) {
	fh, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer fh.Close()
	img, _, err := image.Decode(fh)
	if err != nil {
		return nil, err
	}
	return img, nil
}
