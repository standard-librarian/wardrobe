package catalog

import (
	"time"

	"github.com/standard-librarian/wardrobe/internal/model"
)

// DefaultItems returns a curated starter catalog across all slots so wardrobe works
// immediately out of the box without needing external assets.
func DefaultItems() []model.Item {
	return []model.Item{
		// Base / skin tones
		{ID: "warm-olive", Slot: model.SlotBase, Name: "Warm Olive", Style: "classic", Color: "#D9A47A", Accent: "#C0845A", Tags: []string{"skin"}},
		{ID: "light-peach", Slot: model.SlotBase, Name: "Light Peach", Style: "classic", Color: "#F2C6A0", Accent: "#D9A47F", Tags: []string{"skin"}},
		{ID: "golden-tan", Slot: model.SlotBase, Name: "Golden Tan", Style: "classic", Color: "#C68652", Accent: "#A66A3B", Tags: []string{"skin"}},
		{ID: "deep-espresso", Slot: model.SlotBase, Name: "Deep Espresso", Style: "classic", Color: "#7C4A2D", Accent: "#5C351E", Tags: []string{"skin"}},

		// Hair styles
		{ID: "short-dark", Slot: model.SlotHair, Name: "Short Dark", Style: "short", Color: "#1F2937", Accent: "#374151", Tags: []string{"clean"}},
		{ID: "curly-dark", Slot: model.SlotHair, Name: "Curly Dark", Style: "curly", Color: "#27272A", Accent: "#3F3F46", Tags: []string{"textured"}},
		{ID: "wavy-chestnut", Slot: model.SlotHair, Name: "Wavy Chestnut", Style: "wavy", Color: "#5C3A21", Accent: "#7A4F30", Tags: []string{"casual"}},
		{ID: "fade-black", Slot: model.SlotHair, Name: "Fade Black", Style: "fade", Color: "#111827", Accent: "#1F2937", Tags: []string{"sharp"}},
		{ID: "silver-crop", Slot: model.SlotHair, Name: "Silver Crop", Style: "short", Color: "#CBD5E1", Accent: "#94A3B8", Tags: []string{"modern"}},

		// Tops
		{ID: "hoodie-navy", Slot: model.SlotTop, Name: "Navy Hoodie", Style: "hoodie", Color: "#1E3A5F", Accent: "#38BDF8", Tags: []string{"casual", "cozy"}},
		{ID: "hoodie-charcoal", Slot: model.SlotTop, Name: "Charcoal Hoodie", Style: "hoodie", Color: "#334155", Accent: "#94A3B8", Tags: []string{"urban"}},
		{ID: "tee-slate", Slot: model.SlotTop, Name: "Slate T-Shirt", Style: "tee", Color: "#475569", Accent: "#E2E8F0", Tags: []string{"casual"}},
		{ID: "tee-sage", Slot: model.SlotTop, Name: "Sage Green Tee", Style: "tee", Color: "#3F624D", Accent: "#A7F3D0", Tags: []string{"outdoor"}},
		{ID: "runner-cyan", Slot: model.SlotTop, Name: "Cyan Runner Tee", Style: "runner", Color: "#0284C7", Accent: "#38BDF8", Tags: []string{"sport", "walk"}},
		{ID: "jacket-olive", Slot: model.SlotTop, Name: "Olive Bomber Jacket", Style: "jacket", Color: "#4D5D3B", Accent: "#F59E0B", Tags: []string{"urban", "outerwear"}},
		{ID: "jacket-black", Slot: model.SlotTop, Name: "Black Tech Jacket", Style: "jacket", Color: "#18181B", Accent: "#22D3EE", Tags: []string{"night", "tech"}},
		{ID: "sweater-cream", Slot: model.SlotTop, Name: "Cream Knit Sweater", Style: "sweater", Color: "#E7DFD1", Accent: "#92400E", Tags: []string{"smart"}},

		// Bottoms
		{ID: "jeans-indigo", Slot: model.SlotBottom, Name: "Indigo Jeans", Style: "jeans", Color: "#1E3A8A", Accent: "#3B82F6", Tags: []string{"casual"}},
		{ID: "joggers-charcoal", Slot: model.SlotBottom, Name: "Charcoal Joggers", Style: "joggers", Color: "#27272A", Accent: "#71717A", Tags: []string{"sport", "casual"}},
		{ID: "chinos-khaki", Slot: model.SlotBottom, Name: "Khaki Chinos", Style: "chinos", Color: "#A88B64", Accent: "#785F3E", Tags: []string{"smart"}},
		{ID: "shorts-black", Slot: model.SlotBottom, Name: "Black Running Shorts", Style: "shorts", Color: "#111827", Accent: "#38BDF8", Tags: []string{"sport"}},

		// Shoes
		{ID: "sneakers-white", Slot: model.SlotShoes, Name: "White Sneakers", Style: "sneakers", Color: "#F8FAFC", Accent: "#94A3B8", Tags: []string{"casual"}},
		{ID: "runners-volt", Slot: model.SlotShoes, Name: "Volt Runners", Style: "runners", Color: "#0F172A", Accent: "#A3E635", Tags: []string{"sport"}},
		{ID: "boots-brown", Slot: model.SlotShoes, Name: "Brown Leather Boots", Style: "boots", Color: "#6B3E26", Accent: "#3B2214", Tags: []string{"urban"}},
		{ID: "sneakers-red", Slot: model.SlotShoes, Name: "Crimson Sneakers", Style: "sneakers", Color: "#DC2626", Accent: "#F8FAFC", Tags: []string{"street"}},

		// Accessories
		{ID: "none", Slot: model.SlotAccessory, Name: "No Accessory", Style: "none", Color: "#000000", Accent: "#000000", Tags: []string{"minimal"}},
		{ID: "sunglasses-dark", Slot: model.SlotAccessory, Name: "Dark Sunglasses", Style: "sunglasses", Color: "#0F172A", Accent: "#38BDF8", Tags: []string{"sunny", "cool"}},
		{ID: "cap-black", Slot: model.SlotAccessory, Name: "Black Cap", Style: "cap", Color: "#18181B", Accent: "#F59E0B", Tags: []string{"casual", "walk"}},
		{ID: "cap-navy", Slot: model.SlotAccessory, Name: "Navy Cap", Style: "cap", Color: "#1D4ED8", Accent: "#E0F2FE", Tags: []string{"sport"}},
		{ID: "headphones-silver", Slot: model.SlotAccessory, Name: "Studio Headphones", Style: "headphones", Color: "#E2E8F0", Accent: "#0EA5E9", Tags: []string{"music", "walk"}},
		{ID: "scarf-burgundy", Slot: model.SlotAccessory, Name: "Burgundy Scarf", Style: "scarf", Color: "#881337", Accent: "#FDA4AF", Tags: []string{"winter"}},

		// Backgrounds
		{ID: "ocean", Slot: model.SlotBackground, Name: "Ocean Gradient", Style: "gradient", Color: "#0EA5E9", Accent: "#1E3A8A", Tags: []string{"cool"}},
		{ID: "sunset", Slot: model.SlotBackground, Name: "Sunset Glow", Style: "gradient", Color: "#F97316", Accent: "#BE123C", Tags: []string{"warm"}},
		{ID: "forest", Slot: model.SlotBackground, Name: "Forest Canopy", Style: "gradient", Color: "#10B981", Accent: "#064E3B", Tags: []string{"nature"}},
		{ID: "midnight", Slot: model.SlotBackground, Name: "Midnight Slate", Style: "gradient", Color: "#334155", Accent: "#0F172A", Tags: []string{"dark"}},
		{ID: "amber", Slot: model.SlotBackground, Name: "Desert Amber", Style: "gradient", Color: "#F59E0B", Accent: "#78350F", Tags: []string{"warm"}},
	}
}

// DefaultPresets returns starter outfit presets ready for immediate export.
func DefaultPresets() []model.Outfit {
	now := time.Now().UTC()
	return []model.Outfit{
		{
			Name: "casual",
			Slots: map[model.Slot]string{
				model.SlotBase:       "warm-olive",
				model.SlotHair:       "short-dark",
				model.SlotTop:        "hoodie-navy",
				model.SlotBottom:     "jeans-indigo",
				model.SlotShoes:      "sneakers-white",
				model.SlotAccessory:  "sunglasses-dark",
				model.SlotBackground: "ocean",
			},
			UpdatedAt: now,
		},
		{
			Name: "runner",
			Slots: map[model.Slot]string{
				model.SlotBase:       "warm-olive",
				model.SlotHair:       "fade-black",
				model.SlotTop:        "runner-cyan",
				model.SlotBottom:     "shorts-black",
				model.SlotShoes:      "runners-volt",
				model.SlotAccessory:  "cap-navy",
				model.SlotBackground: "forest",
			},
			UpdatedAt: now,
		},
		{
			Name: "urban",
			Slots: map[model.Slot]string{
				model.SlotBase:       "warm-olive",
				model.SlotHair:       "curly-dark",
				model.SlotTop:        "jacket-black",
				model.SlotBottom:     "joggers-charcoal",
				model.SlotShoes:      "sneakers-red",
				model.SlotAccessory:  "headphones-silver",
				model.SlotBackground: "midnight",
			},
			UpdatedAt: now,
		},
	}
}
