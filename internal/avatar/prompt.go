package avatar

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/standard-librarian/wardrobe/internal/model"
)

// BuildPrompt constructs a deterministic, high-fidelity generation prompt for dressing
// the reference character in the resolved wardrobe outfit. It is used both for the
// official Gemini API and for the subscription-safe prompt/import workflow.
func BuildPrompt(items map[model.Slot]model.Item, refPath, style string) string {
	if strings.TrimSpace(style) == "" {
		style = DefaultStyle
	}

	var b strings.Builder
	if strings.TrimSpace(refPath) != "" {
		fmt.Fprintf(&b, "Create a %s of the exact same person shown in the reference image (%s). ", style, filepath.Base(refPath))
		b.WriteString("Preserve the person's exact facial likeness, facial hair, skin tone, friendly expression, proportions, and 3D Pixar-like art style from the reference image, while replacing only the outfit and background as specified below.\n\n")
	} else {
		fmt.Fprintf(&b, "Create a %s wearing the exact outfit specified below.\n\n", style)
	}

	b.WriteString("Outfit specification:\n")
	if it, ok := items[model.SlotTop]; ok && it.ID != "" {
		fmt.Fprintf(&b, "- Top: %s (style: %s, primary color %s, accent %s)\n", it.Name, nonEmpty(it.Style, "casual"), it.Color, nonEmpty(it.Accent, it.Color))
	}
	if it, ok := items[model.SlotBottom]; ok && it.ID != "" {
		fmt.Fprintf(&b, "- Bottom: %s (style: %s, color %s)\n", it.Name, nonEmpty(it.Style, "casual"), it.Color)
	}
	if it, ok := items[model.SlotShoes]; ok && it.ID != "" {
		fmt.Fprintf(&b, "- Shoes: %s (style: %s, primary color %s, sole/accent %s)\n", it.Name, nonEmpty(it.Style, "sneakers"), it.Color, nonEmpty(it.Accent, it.Color))
	}
	if it, ok := items[model.SlotAccessory]; ok && it.ID != "" && it.ID != "none" && it.Style != "none" {
		fmt.Fprintf(&b, "- Accessory: %s (style: %s, color %s, accent %s)\n", it.Name, nonEmpty(it.Style, "accessory"), it.Color, nonEmpty(it.Accent, it.Color))
	} else {
		b.WriteString("- Accessory: none\n")
	}
	if it, ok := items[model.SlotHair]; ok && it.ID != "" {
		fmt.Fprintf(&b, "- Hair styling hint: %s (%s, %s)\n", it.Name, nonEmpty(it.Style, "natural"), it.Color)
	}
	if it, ok := items[model.SlotBackground]; ok && it.ID != "" {
		fmt.Fprintf(&b, "- Background: clean soft %s gradient from %s to %s\n", it.Name, it.Color, nonEmpty(it.Accent, it.Color))
	}

	b.WriteString("\nComposition & quality requirements:\n")
	b.WriteString("- Square 1:1 framing, full-body centered character from head to toe with slight breathing room around the head and feet.\n")
	b.WriteString("- Natural upright walking or standing pose, crisp studio 3D lighting, soft ground contact shadow, no text, no watermark, no extra objects.\n")
	return b.String()
}

func nonEmpty(v, fallback string) string {
	if strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return fallback
}
