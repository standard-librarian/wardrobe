package model

import "time"

// Slot identifies an avatar clothing/style category.
type Slot string

const (
	SlotBase       Slot = "base"
	SlotHair       Slot = "hair"
	SlotTop        Slot = "top"
	SlotBottom     Slot = "bottom"
	SlotShoes      Slot = "shoes"
	SlotAccessory  Slot = "accessory"
	SlotBackground Slot = "background"
)

// AllSlots lists slots in canonical display/editing order.
var AllSlots = []Slot{
	SlotTop,
	SlotBottom,
	SlotShoes,
	SlotAccessory,
	SlotHair,
	SlotBase,
	SlotBackground,
}

// ValidSlot reports whether s is a supported wardrobe slot.
func ValidSlot(s Slot) bool {
	for _, candidate := range AllSlots {
		if candidate == s {
			return true
		}
	}
	return false
}

// Item represents a single wardrobe piece (built-in or user-added).
type Item struct {
	ID     string   `json:"id"`
	Slot   Slot     `json:"slot"`
	Name   string   `json:"name"`
	Style  string   `json:"style,omitempty"`  // e.g. hoodie, tee, jacket, cap, sunglasses, headphones
	Color  string   `json:"color"`            // Primary hex color (#RRGGBB)
	Accent string   `json:"accent,omitempty"` // Secondary hex color
	Image  string   `json:"image,omitempty"`  // Optional custom PNG/JPEG overlay path
	Tags   []string `json:"tags,omitempty"`
}

// Outfit selects one item ID per slot and can be saved as a named preset.
type Outfit struct {
	Name      string          `json:"name"`
	Slots     map[Slot]string `json:"slots"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// Manifest is the machine-readable export manifest consumed by mapshot or external pipelines.
type Manifest struct {
	Version        string        `json:"version"`
	Preset         string        `json:"preset"`
	ImagePath      string        `json:"image_path"`
	Format         string        `json:"format"`
	Size           int           `json:"size"`
	AvatarSource   string        `json:"avatar_source,omitempty"`
	AvatarCacheKey string        `json:"avatar_cache_key,omitempty"`
	RefImage       string        `json:"ref_image,omitempty"`
	Outfit         Outfit        `json:"outfit"`
	Items          map[Slot]Item `json:"items"`
	ExportedAt     time.Time     `json:"exported_at"`
}
