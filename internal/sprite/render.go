package sprite

import (
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"io"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/standard-librarian/wardrobe/internal/model"
)

// RenderPNG renders an anti-aliased character avatar sprite for the resolved outfit items
// and writes PNG bytes to w.
func RenderPNG(w io.Writer, items map[model.Slot]model.Item, size int) error {
	img, err := ComposeImage(items, size)
	if err != nil {
		return err
	}
	return png.Encode(w, img)
}

// RenderCachedAvatarPNG loads a cached 3D avatar image from srcPath, scales it smoothly
// into a square size x size PNG while strictly preserving aspect ratio (never squashing),
// and writes PNG bytes to w. When size <= 0, the original image dimensions are preserved.
func RenderCachedAvatarPNG(w io.Writer, srcPath string, size int) error {
	fh, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("open cached avatar %s: %w", srcPath, err)
	}
	defer fh.Close()

	src, _, err := image.Decode(fh)
	if err != nil {
		return fmt.Errorf("decode cached avatar %s: %w", srcPath, err)
	}
	if size <= 0 || (src.Bounds().Dx() == size && src.Bounds().Dy() == size) {
		return png.Encode(w, src)
	}
	resized := ResizeContainSquare(src, size)
	return png.Encode(w, resized)
}

// ResizeContainSquare scales src smoothly into a size x size RGBA canvas while preserving
// exact aspect ratio (letterboxing with edge-matched/transparent margin if non-square).
func ResizeContainSquare(src image.Image, size int) *image.RGBA {
	if size <= 0 {
		size = 256
	}
	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw <= 0 || sh <= 0 {
		return dst
	}

	scale := math.Min(float64(size)/float64(sw), float64(size)/float64(sh))
	tw := int(math.Round(float64(sw) * scale))
	th := int(math.Round(float64(sh) * scale))
	if tw < 1 {
		tw = 1
	}
	if th < 1 {
		th = 1
	}
	offX := (size - tw) / 2
	offY := (size - th) / 2

	for y := 0; y < th; y++ {
		sy0 := float64(y) * float64(sh) / float64(th)
		sy1 := float64(y+1) * float64(sh) / float64(th)
		for x := 0; x < tw; x++ {
			sx0 := float64(x) * float64(sw) / float64(tw)
			sx1 := float64(x+1) * float64(sw) / float64(tw)
			dst.SetRGBA(offX+x, offY+y, sampleAreaOrBilinear(src, sb, sx0, sy0, sx1, sy1))
		}
	}
	return dst
}

func sampleAreaOrBilinear(src image.Image, sb image.Rectangle, x0, y0, x1, y1 float64) color.RGBA {
	// Downscaling: area average across covered source pixels for crisp anti-aliased detail.
	if (x1-x0) > 1.0 || (y1-y0) > 1.0 {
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
		var sumR, sumG, sumB, sumA, totalW float64
		for py := iy0; py < iy1; py++ {
			wy := math.Min(float64(py+1), y1) - math.Max(float64(py), y0)
			if wy <= 0 {
				continue
			}
			for px := ix0; px < ix1; px++ {
				wx := math.Min(float64(px+1), x1) - math.Max(float64(px), x0)
				if wx <= 0 {
					continue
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
			R: clampU8(sumR / totalW),
			G: clampU8(sumG / totalW),
			B: clampU8(sumB / totalW),
			A: clampU8(sumA / totalW),
		}
	}

	// Upscaling / 1:1: bilinear interpolation around center.
	cx := (x0+x1)*0.5 - 0.5
	cy := (y0+y1)*0.5 - 0.5
	if cx < 0 {
		cx = 0
	}
	if cy < 0 {
		cy = 0
	}
	maxX := float64(sb.Dx() - 1)
	maxY := float64(sb.Dy() - 1)
	if cx > maxX {
		cx = maxX
	}
	if cy > maxY {
		cy = maxY
	}
	fx := int(math.Floor(cx))
	fy := int(math.Floor(cy))
	nx := fx + 1
	ny := fy + 1
	if nx >= sb.Dx() {
		nx = sb.Dx() - 1
	}
	if ny >= sb.Dy() {
		ny = sb.Dy() - 1
	}
	tx := cx - float64(fx)
	ty := cy - float64(fy)

	r00, g00, b00, a00 := src.At(sb.Min.X+fx, sb.Min.Y+fy).RGBA()
	r10, g10, b10, a10 := src.At(sb.Min.X+nx, sb.Min.Y+fy).RGBA()
	r01, g01, b01, a01 := src.At(sb.Min.X+fx, sb.Min.Y+ny).RGBA()
	r11, g11, b11, a11 := src.At(sb.Min.X+nx, sb.Min.Y+ny).RGBA()

	bilerp := func(c00, c10, c01, c11 uint32) uint8 {
		top := lerp(float64(c00>>8), float64(c10>>8), tx)
		bot := lerp(float64(c01>>8), float64(c11>>8), tx)
		return clampU8(lerp(top, bot, ty))
	}
	return color.RGBA{
		R: bilerp(r00, r10, r01, r11),
		G: bilerp(g00, g10, g01, g11),
		B: bilerp(b00, b10, b01, b11),
		A: bilerp(a00, a10, a01, a11),
	}
}

// ComposeImage builds a crisp, stylized, anti-aliased square avatar image (default 256x256).
func ComposeImage(items map[model.Slot]model.Item, size int) (*image.RGBA, error) {
	if size <= 0 {
		size = 256
	}
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	s := float64(size) / 256.0 // Normalized coordinates on a 256x256 design grid

	bgItem := items[model.SlotBackground]
	baseItem := items[model.SlotBase]
	hairItem := items[model.SlotHair]
	topItem := items[model.SlotTop]
	bottomItem := items[model.SlotBottom]
	shoesItem := items[model.SlotShoes]
	accItem := items[model.SlotAccessory]

	bgTop := parseHex(bgItem.Color, color.RGBA{14, 165, 233, 255})
	bgBot := parseHex(bgItem.Accent, color.RGBA{30, 58, 138, 255})
	skin := parseHex(baseItem.Color, color.RGBA{217, 164, 122, 255})
	skinShade := parseHex(baseItem.Accent, color.RGBA{192, 132, 90, 255})
	hairCol := parseHex(hairItem.Color, color.RGBA{31, 41, 55, 255})
	hairAccent := parseHex(hairItem.Accent, color.RGBA{55, 65, 81, 255})
	topCol := parseHex(topItem.Color, color.RGBA{30, 58, 95, 255})
	topAccent := parseHex(topItem.Accent, color.RGBA{56, 189, 248, 255})
	botCol := parseHex(bottomItem.Color, color.RGBA{30, 58, 138, 255})
	shoeCol := parseHex(shoesItem.Color, color.RGBA{248, 250, 252, 255})
	shoeAccent := parseHex(shoesItem.Accent, color.RGBA{148, 163, 184, 255})
	accCol := parseHex(accItem.Color, color.RGBA{15, 23, 42, 255})
	accAccent := parseHex(accItem.Accent, color.RGBA{56, 189, 248, 255})

	// 1. Background gradient + subtle radial highlight
	for y := 0; y < size; y++ {
		ty := float64(y) / float64(size)
		for x := 0; x < size; x++ {
			tx := float64(x) / float64(size)
			r := lerp(float64(bgTop.R), float64(bgBot.R), ty)
			g := lerp(float64(bgTop.G), float64(bgBot.G), ty)
			b := lerp(float64(bgTop.B), float64(bgBot.B), ty)
			// Soft spotlight near upper-center
			dist := math.Hypot(tx-0.5, ty-0.32)
			glow := math.Max(0, 1.0-dist*1.4) * 28.0
			img.SetRGBA(x, y, color.RGBA{
				R: clampU8(r + glow),
				G: clampU8(g + glow),
				B: clampU8(b + glow),
				A: 255,
			})
		}
	}

	// Ground contact shadow
	fillEllipse(img, 128*s, 232*s, 54*s, 11*s, color.RGBA{0, 0, 0, 55})

	// 2. Shoes (feet at bottom)
	fillRoundRect(img, 92*s, 214*s, 30*s, 18*s, 7*s, shoeCol)
	fillRoundRect(img, 134*s, 214*s, 30*s, 18*s, 7*s, shoeCol)
	// Shoe sole / accent stripe
	fillRoundRect(img, 92*s, 226*s, 30*s, 6*s, 3*s, shoeAccent)
	fillRoundRect(img, 134*s, 226*s, 30*s, 6*s, 3*s, shoeAccent)

	// 3. Bottoms (legs/pants or shorts)
	if bottomItem.Style == "shorts" {
		// Lower legs (skin)
		fillRoundRect(img, 100*s, 192*s, 18*s, 26*s, 6*s, skin)
		fillRoundRect(img, 138*s, 192*s, 18*s, 26*s, 6*s, skin)
		// Shorts
		fillRoundRect(img, 96*s, 174*s, 64*s, 24*s, 8*s, botCol)
		fillRoundRect(img, 96*s, 182*s, 27*s, 20*s, 6*s, botCol)
		fillRoundRect(img, 133*s, 182*s, 27*s, 20*s, 6*s, botCol)
	} else {
		fillRoundRect(img, 96*s, 174*s, 64*s, 22*s, 8*s, botCol)
		fillRoundRect(img, 98*s, 182*s, 24*s, 36*s, 7*s, botCol)
		fillRoundRect(img, 134*s, 182*s, 24*s, 36*s, 7*s, botCol)
	}

	// 4. Arms & Hands
	fillRoundRect(img, 66*s, 128*s, 22*s, 48*s, 10*s, topCol)
	fillRoundRect(img, 168*s, 128*s, 22*s, 48*s, 10*s, topCol)
	fillCircle(img, 77*s, 176*s, 9.5*s, skin)
	fillCircle(img, 179*s, 176*s, 9.5*s, skin)

	// 5. Torso / Top
	fillRoundRect(img, 84*s, 120*s, 88*s, 62*s, 20*s, topCol)

	// Top style details
	switch topItem.Style {
	case "hoodie":
		// Hood collar + drawstrings + kangaroo pocket
		fillEllipse(img, 128*s, 124*s, 30*s, 12*s, darken(topCol, 0.82))
		fillRoundRect(img, 118*s, 128*s, 3.5*s, 24*s, 1.5*s, topAccent)
		fillRoundRect(img, 134*s, 128*s, 3.5*s, 24*s, 1.5*s, topAccent)
		fillRoundRect(img, 102*s, 154*s, 52*s, 20*s, 8*s, darken(topCol, 0.85))
	case "jacket":
		// Inner tee + center zipper + accent chest stripe
		fillRoundRect(img, 118*s, 122*s, 20*s, 58*s, 4*s, color.RGBA{241, 245, 249, 255})
		fillRoundRect(img, 126.5*s, 122*s, 3*s, 58*s, 1*s, topAccent)
		fillRoundRect(img, 92*s, 140*s, 20*s, 4*s, 2*s, topAccent)
		fillRoundRect(img, 144*s, 140*s, 20*s, 4*s, 2*s, topAccent)
	case "runner":
		// Athletic V-stripe
		fillRoundRect(img, 86*s, 138*s, 84*s, 8*s, 3*s, topAccent)
		fillRoundRect(img, 86*s, 150*s, 84*s, 4*s, 2*s, color.RGBA{255, 255, 255, 190})
	case "sweater":
		// Ribbed collar & hem
		fillRoundRect(img, 106*s, 118*s, 44*s, 10*s, 5*s, topAccent)
		fillRoundRect(img, 86*s, 174*s, 84*s, 7*s, 3*s, topAccent)
	default: // tee
		fillEllipse(img, 128*s, 124*s, 20*s, 8*s, topAccent)
	}

	// 6. Neck + Head + Ears
	fillRoundRect(img, 116*s, 104*s, 24*s, 22*s, 8*s, skinShade)
	fillCircle(img, 82*s, 82*s, 11*s, skinShade)
	fillCircle(img, 174*s, 82*s, 11*s, skinShade)
	fillCircle(img, 128*s, 78*s, 46*s, skin)

	// 7. Hair (behind/on top of head)
	switch hairItem.Style {
	case "curly":
		for _, c := range [][3]float64{
			{96, 48, 16}, {114, 38, 18}, {132, 36, 18}, {150, 42, 17},
			{164, 54, 15}, {88, 62, 14}, {168, 66, 13},
		} {
			fillCircle(img, c[0]*s, c[1]*s, c[2]*s, hairCol)
		}
		fillCircle(img, 122*s, 42*s, 10*s, hairAccent)
	case "wavy":
		fillEllipse(img, 128*s, 46*s, 48*s, 24*s, hairCol)
		fillEllipse(img, 90*s, 64*s, 14*s, 24*s, hairCol)
		fillEllipse(img, 166*s, 64*s, 14*s, 24*s, hairCol)
		fillEllipse(img, 122*s, 42*s, 28*s, 10*s, hairAccent)
	case "fade":
		fillEllipse(img, 128*s, 42*s, 40*s, 16*s, hairCol)
		fillRoundRect(img, 92*s, 32*s, 72*s, 18*s, 8*s, hairCol)
	default: // short
		fillEllipse(img, 128*s, 46*s, 46*s, 22*s, hairCol)
		fillEllipse(img, 88*s, 58*s, 10*s, 16*s, hairCol)
		fillEllipse(img, 168*s, 58*s, 10*s, 16*s, hairCol)
		fillEllipse(img, 118*s, 42*s, 22*s, 8*s, hairAccent)
	}

	// 8. Face (eyes, blush, friendly smile)
	eyeCol := color.RGBA{24, 24, 27, 255}
	fillCircle(img, 111*s, 80*s, 4.8*s, eyeCol)
	fillCircle(img, 145*s, 80*s, 4.8*s, eyeCol)
	// Eye sparkle
	fillCircle(img, 112.5*s, 78.5*s, 1.6*s, color.RGBA{255, 255, 255, 230})
	fillCircle(img, 146.5*s, 78.5*s, 1.6*s, color.RGBA{255, 255, 255, 230})
	// Soft cheek blush
	fillEllipse(img, 99*s, 91*s, 7*s, 4*s, color.RGBA{244, 114, 182, 65})
	fillEllipse(img, 157*s, 91*s, 7*s, 4*s, color.RGBA{244, 114, 182, 65})
	// Smile arc
	drawSmile(img, 128*s, 94*s, 13*s, 2.5*s, color.RGBA{92, 48, 36, 220})

	// 9. Accessories
	switch accItem.Style {
	case "sunglasses":
		fillRoundRect(img, 94*s, 71*s, 29*s, 17*s, 5*s, accCol)
		fillRoundRect(img, 133*s, 71*s, 29*s, 17*s, 5*s, accCol)
		fillRoundRect(img, 121*s, 76*s, 14*s, 4*s, 2*s, accCol)
		// Lens glint
		fillRoundRect(img, 99*s, 74*s, 8*s, 3*s, 1.5*s, accAccent)
		fillRoundRect(img, 138*s, 74*s, 8*s, 3*s, 1.5*s, accAccent)
	case "cap":
		fillEllipse(img, 128*s, 44*s, 48*s, 22*s, accCol)
		fillRoundRect(img, 84*s, 48*s, 96*s, 11*s, 5*s, darken(accCol, 0.8))
		fillCircle(img, 128*s, 42*s, 6*s, accAccent)
	case "headphones":
		drawArc(img, 128*s, 76*s, 50*s, 6*s, math.Pi, 2*math.Pi, accCol)
		fillRoundRect(img, 72*s, 66*s, 14*s, 30*s, 6*s, accCol)
		fillRoundRect(img, 170*s, 66*s, 14*s, 30*s, 6*s, accCol)
		fillRoundRect(img, 76*s, 72*s, 5*s, 18*s, 2*s, accAccent)
		fillRoundRect(img, 175*s, 72*s, 5*s, 18*s, 2*s, accAccent)
	case "scarf":
		fillRoundRect(img, 96*s, 112*s, 64*s, 18*s, 8*s, accCol)
		fillRoundRect(img, 134*s, 122*s, 18*s, 34*s, 6*s, accCol)
		fillRoundRect(img, 98*s, 119*s, 60*s, 3.5*s, 1.5*s, accAccent)
	}

	// 10. Optional custom PNG/JPEG overlays attached to any item
	for _, slot := range []model.Slot{model.SlotBackground, model.SlotBase, model.SlotBottom, model.SlotShoes, model.SlotTop, model.SlotHair, model.SlotAccessory} {
		it, ok := items[slot]
		if !ok || strings.TrimSpace(it.Image) == "" {
			continue
		}
		if err := overlayImageFile(img, it.Image); err != nil {
			return nil, fmt.Errorf("overlay %s image %s: %w", slot, it.Image, err)
		}
	}

	return img, nil
}

// RenderSVG writes a clean standalone vector SVG avatar matching the outfit palette.
func RenderSVG(w io.Writer, items map[model.Slot]model.Item, size int) error {
	if size <= 0 {
		size = 256
	}
	bg1 := hexOr(items[model.SlotBackground].Color, "#0EA5E9")
	bg2 := hexOr(items[model.SlotBackground].Accent, "#1E3A8A")
	skin := hexOr(items[model.SlotBase].Color, "#D9A47A")
	hair := hexOr(items[model.SlotHair].Color, "#1F2937")
	top := hexOr(items[model.SlotTop].Color, "#1E3A5F")
	topAcc := hexOr(items[model.SlotTop].Accent, "#38BDF8")
	bot := hexOr(items[model.SlotBottom].Color, "#1E3A8A")
	shoe := hexOr(items[model.SlotShoes].Color, "#F8FAFC")
	acc := items[model.SlotAccessory]

	accSVG := ""
	switch acc.Style {
	case "sunglasses":
		c := hexOr(acc.Color, "#0F172A")
		accSVG = fmt.Sprintf(`<rect x="94" y="71" width="29" height="17" rx="5" fill="%s"/><rect x="133" y="71" width="29" height="17" rx="5" fill="%s"/><rect x="121" y="76" width="14" height="4" rx="2" fill="%s"/>`, c, c, c)
	case "cap":
		c := hexOr(acc.Color, "#18181B")
		a := hexOr(acc.Accent, "#F59E0B")
		accSVG = fmt.Sprintf(`<ellipse cx="128" cy="44" rx="48" ry="22" fill="%s"/><rect x="84" y="48" width="96" height="11" rx="5" fill="%s"/><circle cx="128" cy="42" r="6" fill="%s"/>`, c, c, a)
	case "headphones":
		c := hexOr(acc.Color, "#E2E8F0")
		accSVG = fmt.Sprintf(`<path d="M 78 76 A 50 50 0 0 1 178 76" fill="none" stroke="%s" stroke-width="8" stroke-linecap="round"/><rect x="72" y="66" width="14" height="30" rx="6" fill="%s"/><rect x="170" y="66" width="14" height="30" rx="6" fill="%s"/>`, c, c, c)
	case "scarf":
		c := hexOr(acc.Color, "#881337")
		accSVG = fmt.Sprintf(`<rect x="96" y="112" width="64" height="18" rx="8" fill="%s"/><rect x="134" y="122" width="18" height="34" rx="6" fill="%s"/>`, c, c)
	}

	svg := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 256 256">
  <defs>
    <linearGradient id="bg" x1="0" y1="0" x2="0" y2="1">
      <stop offset="0%%" stop-color="%s"/>
      <stop offset="100%%" stop-color="%s"/>
    </linearGradient>
  </defs>
  <rect width="256" height="256" fill="url(#bg)"/>
  <ellipse cx="128" cy="232" rx="54" ry="11" fill="#000000" opacity="0.22"/>
  <rect x="92" y="214" width="30" height="18" rx="7" fill="%s"/>
  <rect x="134" y="214" width="30" height="18" rx="7" fill="%s"/>
  <rect x="96" y="174" width="64" height="22" rx="8" fill="%s"/>
  <rect x="98" y="182" width="24" height="36" rx="7" fill="%s"/>
  <rect x="134" y="182" width="24" height="36" rx="7" fill="%s"/>
  <rect x="66" y="128" width="22" height="48" rx="10" fill="%s"/>
  <rect x="168" y="128" width="22" height="48" rx="10" fill="%s"/>
  <circle cx="77" cy="176" r="9.5" fill="%s"/>
  <circle cx="179" cy="176" r="9.5" fill="%s"/>
  <rect x="84" y="120" width="88" height="62" rx="20" fill="%s"/>
  <rect x="118" y="128" width="4" height="24" rx="2" fill="%s"/>
  <rect x="134" y="128" width="4" height="24" rx="2" fill="%s"/>
  <rect x="116" y="104" width="24" height="22" rx="8" fill="%s"/>
  <circle cx="128" cy="78" r="46" fill="%s"/>
  <ellipse cx="128" cy="46" rx="46" ry="22" fill="%s"/>
  <circle cx="111" cy="80" r="4.8" fill="#18181b"/>
  <circle cx="145" cy="80" r="4.8" fill="#18181b"/>
  <path d="M 116 94 Q 128 106 140 94" fill="none" stroke="#5c3024" stroke-width="3.2" stroke-linecap="round"/>
  %s
</svg>
`, size, size, bg1, bg2, shoe, shoe, bot, bot, bot, top, top, skin, skin, top, topAcc, topAcc, skin, skin, hair, accSVG)

	_, err := io.WriteString(w, svg)
	return err
}

func overlayImageFile(dst *image.RGBA, path string) error {
	fh, err := os.Open(path)
	if err != nil {
		return err
	}
	defer fh.Close()
	src, _, err := image.Decode(fh)
	if err != nil {
		return err
	}
	db := dst.Bounds()
	sb := src.Bounds()
	for y := db.Min.Y; y < db.Max.Y; y++ {
		sy := sb.Min.Y + (y-db.Min.Y)*sb.Dy()/db.Dy()
		for x := db.Min.X; x < db.Max.X; x++ {
			sx := sb.Min.X + (x-db.Min.X)*sb.Dx()/db.Dx()
			r, g, b, a := src.At(sx, sy).RGBA()
			blendPixel(dst, x, y, color.RGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)}, 1.0)
		}
	}
	return nil
}

func blendPixel(img *image.RGBA, x, y int, c color.RGBA, cov float64) {
	if cov <= 0 || !image.Pt(x, y).In(img.Bounds()) {
		return
	}
	if cov > 1 {
		cov = 1
	}
	sa := (float64(c.A) / 255.0) * cov
	if sa <= 0 {
		return
	}
	idx := img.PixOffset(x, y)
	dr := float64(img.Pix[idx+0])
	dg := float64(img.Pix[idx+1])
	db := float64(img.Pix[idx+2])
	da := float64(img.Pix[idx+3]) / 255.0

	outA := sa + da*(1-sa)
	if outA <= 0 {
		return
	}
	img.Pix[idx+0] = clampU8((float64(c.R)*sa + dr*da*(1-sa)) / outA)
	img.Pix[idx+1] = clampU8((float64(c.G)*sa + dg*da*(1-sa)) / outA)
	img.Pix[idx+2] = clampU8((float64(c.B)*sa + db*da*(1-sa)) / outA)
	img.Pix[idx+3] = clampU8(outA * 255.0)
}

func fillCircle(img *image.RGBA, cx, cy, r float64, c color.RGBA) {
	minX := int(math.Floor(cx - r - 2))
	maxX := int(math.Ceil(cx + r + 2))
	minY := int(math.Floor(cy - r - 2))
	maxY := int(math.Ceil(cy + r + 2))
	for y := minY; y <= maxY; y++ {
		dy := float64(y) + 0.5 - cy
		for x := minX; x <= maxX; x++ {
			dx := float64(x) + 0.5 - cx
			cov := r + 0.5 - math.Hypot(dx, dy)
			if cov > 0 {
				blendPixel(img, x, y, c, cov)
			}
		}
	}
}

func fillEllipse(img *image.RGBA, cx, cy, rx, ry float64, c color.RGBA) {
	minX := int(math.Floor(cx - rx - 2))
	maxX := int(math.Ceil(cx + rx + 2))
	minY := int(math.Floor(cy - ry - 2))
	maxY := int(math.Ceil(cy + ry + 2))
	minR := math.Min(rx, ry)
	for y := minY; y <= maxY; y++ {
		dy := (float64(y) + 0.5 - cy) / ry
		for x := minX; x <= maxX; x++ {
			dx := (float64(x) + 0.5 - cx) / rx
			d := math.Hypot(dx, dy)
			cov := (1.0-d)*minR + 0.5
			if cov > 0 {
				blendPixel(img, x, y, c, cov)
			}
		}
	}
}

func fillRoundRect(img *image.RGBA, x, y, w, h, r float64, c color.RGBA) {
	minX := int(math.Floor(x)) - 1
	maxX := int(math.Ceil(x+w)) + 1
	minY := int(math.Floor(y)) - 1
	maxY := int(math.Ceil(y+h)) + 1
	cx := x + w/2.0
	cy := y + h/2.0
	hx := w/2.0 - r
	hy := h/2.0 - r
	for py := minY; py <= maxY; py++ {
		dy := math.Abs(float64(py)+0.5-cy) - hy
		for px := minX; px <= maxX; px++ {
			dx := math.Abs(float64(px)+0.5-cx) - hx
			sdf := math.Hypot(math.Max(dx, 0), math.Max(dy, 0)) + math.Min(math.Max(dx, dy), 0) - r
			cov := 0.5 - sdf
			if cov > 0 {
				blendPixel(img, px, py, c, cov)
			}
		}
	}
}

func drawSmile(img *image.RGBA, cx, cy, r, thickness float64, c color.RGBA) {
	steps := 48
	for i := 0; i <= steps; i++ {
		ang := 0.2*math.Pi + (0.6*math.Pi)*float64(i)/float64(steps)
		px := cx + r*math.Cos(ang)
		py := cy + r*0.55*math.Sin(ang)
		fillCircle(img, px, py, thickness*0.65, c)
	}
}

func drawArc(img *image.RGBA, cx, cy, r, thickness, startAng, endAng float64, c color.RGBA) {
	steps := 96
	for i := 0; i <= steps; i++ {
		ang := startAng + (endAng-startAng)*float64(i)/float64(steps)
		px := cx + r*math.Cos(ang)
		py := cy + r*math.Sin(ang)
		fillCircle(img, px, py, thickness*0.5, c)
	}
}

func parseHex(hex string, fallback color.RGBA) color.RGBA {
	s := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(s) != 6 {
		return fallback
	}
	r, e1 := strconv.ParseUint(s[0:2], 16, 8)
	g, e2 := strconv.ParseUint(s[2:4], 16, 8)
	b, e3 := strconv.ParseUint(s[4:6], 16, 8)
	if e1 != nil || e2 != nil || e3 != nil {
		return fallback
	}
	return color.RGBA{uint8(r), uint8(g), uint8(b), 255}
}

func hexOr(s, fallback string) string {
	if strings.HasPrefix(strings.TrimSpace(s), "#") && len(strings.TrimSpace(s)) == 7 {
		return strings.TrimSpace(s)
	}
	return fallback
}

func darken(c color.RGBA, factor float64) color.RGBA {
	return color.RGBA{
		R: clampU8(float64(c.R) * factor),
		G: clampU8(float64(c.G) * factor),
		B: clampU8(float64(c.B) * factor),
		A: c.A,
	}
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

func clampU8(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(math.Round(v))
}
