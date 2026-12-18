package catalog

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/standard-librarian/wardrobe/internal/config"
	"github.com/standard-librarian/wardrobe/internal/model"
)

// Store manages wardrobe items, saved outfit presets, and the active outfit.
type Store struct {
	Paths *config.Paths
}

// Open initializes a Store rooted at ~/.config/wardrobe (seeding starter items/presets on first run).
func Open() (*Store, error) {
	paths, err := config.ResolvePaths()
	if err != nil {
		return nil, err
	}
	st := &Store{Paths: paths}
	if err := st.EnsureInitialized(false); err != nil {
		return nil, err
	}
	return st, nil
}

// EnsureInitialized creates directories and seeds starter items & presets if missing (or if force is true).
func (s *Store) EnsureInitialized(force bool) error {
	for _, dir := range []string{s.Paths.Root, s.Paths.OutfitsDir, s.Paths.ExportsDir, s.Paths.AvatarCacheDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create dir %s: %w", dir, err)
		}
	}

	if force || !fileExists(s.Paths.ItemsFile) {
		if err := s.SaveItems(DefaultItems()); err != nil {
			return err
		}
	}

	presets := DefaultPresets()
	for _, p := range presets {
		path := s.outfitPath(p.Name)
		if force || !fileExists(path) {
			if err := s.SaveOutfit(p); err != nil {
				return err
			}
		}
	}

	if force || !fileExists(s.Paths.Current) {
		cur := presets[0]
		cur.Name = "current"
		if err := s.SaveCurrent(cur); err != nil {
			return err
		}
	}
	return nil
}

// LoadItems returns all items in items.json.
func (s *Store) LoadItems() ([]model.Item, error) {
	data, err := os.ReadFile(s.Paths.ItemsFile)
	if err != nil {
		return nil, fmt.Errorf("read items: %w", err)
	}
	var items []model.Item
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("parse items: %w", err)
	}
	return items, nil
}

// SaveItems writes the catalog back to items.json.
func (s *Store) SaveItems(items []model.Item) error {
	raw, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	return os.WriteFile(s.Paths.ItemsFile, raw, 0o644)
}

// UpsertItem adds or replaces an item matching (Slot, ID).
func (s *Store) UpsertItem(item model.Item) error {
	if !model.ValidSlot(item.Slot) {
		return fmt.Errorf("invalid slot %q", item.Slot)
	}
	if strings.TrimSpace(item.ID) == "" {
		return errors.New("item id is required")
	}
	items, err := s.LoadItems()
	if err != nil {
		return err
	}
	replaced := false
	for i := range items {
		if items[i].Slot == item.Slot && items[i].ID == item.ID {
			items[i] = item
			replaced = true
			break
		}
	}
	if !replaced {
		items = append(items, item)
	}
	return s.SaveItems(items)
}

// ItemsBySlot returns all items in a given slot.
func (s *Store) ItemsBySlot(slot model.Slot) ([]model.Item, error) {
	items, err := s.LoadItems()
	if err != nil {
		return nil, err
	}
	var out []model.Item
	for _, it := range items {
		if it.Slot == slot {
			out = append(out, it)
		}
	}
	return out, nil
}

// FindItem finds an item by slot and ID (also matches case-insensitive ID or name).
func (s *Store) FindItem(slot model.Slot, query string) (model.Item, bool, error) {
	items, err := s.ItemsBySlot(slot)
	if err != nil {
		return model.Item{}, false, err
	}
	q := strings.ToLower(strings.TrimSpace(query))
	for _, it := range items {
		if strings.ToLower(it.ID) == q || strings.ToLower(it.Name) == q {
			return it, true, nil
		}
	}
	return model.Item{}, false, nil
}

// SaveOutfit persists an outfit preset under outfits/<name>.json.
func (s *Store) SaveOutfit(o model.Outfit) error {
	name := sanitizeName(o.Name)
	if name == "" {
		return errors.New("outfit preset name is required")
	}
	o.Name = name
	o.UpdatedAt = time.Now().UTC()
	raw, err := json.MarshalIndent(o, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	return os.WriteFile(s.outfitPath(name), raw, 0o644)
}

// LoadOutfit loads a named preset (or "current" when name is empty/"current").
func (s *Store) LoadOutfit(name string) (*model.Outfit, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" || trimmed == "current" {
		return s.LoadCurrent()
	}
	path := s.outfitPath(sanitizeName(trimmed))
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("outfit preset %q not found: %w", name, err)
	}
	var o model.Outfit
	if err := json.Unmarshal(data, &o); err != nil {
		return nil, fmt.Errorf("parse outfit %q: %w", name, err)
	}
	if o.Slots == nil {
		o.Slots = map[model.Slot]string{}
	}
	return &o, nil
}

// SaveCurrent saves the active outfit.
func (s *Store) SaveCurrent(o model.Outfit) error {
	if o.Name == "" {
		o.Name = "current"
	}
	o.UpdatedAt = time.Now().UTC()
	raw, err := json.MarshalIndent(o, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	return os.WriteFile(s.Paths.Current, raw, 0o644)
}

// LoadCurrent loads the active outfit.
func (s *Store) LoadCurrent() (*model.Outfit, error) {
	data, err := os.ReadFile(s.Paths.Current)
	if err != nil {
		return nil, fmt.Errorf("load current outfit: %w", err)
	}
	var o model.Outfit
	if err := json.Unmarshal(data, &o); err != nil {
		return nil, fmt.Errorf("parse current outfit: %w", err)
	}
	if o.Slots == nil {
		o.Slots = map[model.Slot]string{}
	}
	return &o, nil
}

// ListOutfits lists all saved preset outfits sorted by name.
func (s *Store) ListOutfits() ([]model.Outfit, error) {
	entries, err := os.ReadDir(s.Paths.OutfitsDir)
	if err != nil {
		return nil, err
	}
	var out []model.Outfit
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		name := strings.TrimSuffix(e.Name(), ".json")
		if o, err := s.LoadOutfit(name); err == nil {
			out = append(out, *o)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// ResolveOutfitItems resolves every slot in outfit into its full model.Item.
func (s *Store) ResolveOutfitItems(o *model.Outfit) (map[model.Slot]model.Item, error) {
	all, err := s.LoadItems()
	if err != nil {
		return nil, err
	}
	bySlot := map[model.Slot][]model.Item{}
	for _, it := range all {
		bySlot[it.Slot] = append(bySlot[it.Slot], it)
	}
	resolved := make(map[model.Slot]model.Item, len(model.AllSlots))
	for _, slot := range model.AllSlots {
		targetID := o.Slots[slot]
		var found *model.Item
		for i := range bySlot[slot] {
			if bySlot[slot][i].ID == targetID {
				found = &bySlot[slot][i]
				break
			}
		}
		if found == nil && len(bySlot[slot]) > 0 {
			found = &bySlot[slot][0]
		}
		if found != nil {
			resolved[slot] = *found
		}
	}
	return resolved, nil
}

func (s *Store) outfitPath(name string) string {
	return filepath.Join(s.Paths.OutfitsDir, name+".json")
}

func sanitizeName(name string) string {
	name = strings.TrimSpace(strings.ToLower(name))
	name = strings.ReplaceAll(name, " ", "-")
	name = strings.ReplaceAll(name, string(filepath.Separator), "_")
	name = strings.ReplaceAll(name, "..", "_")
	return name
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
