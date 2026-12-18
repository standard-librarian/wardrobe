package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// Dir returns the active wardrobe configuration directory (~/.config/wardrobe).
func Dir() (string, error) {
	if custom := os.Getenv("WARDROBE_CONFIG_DIR"); custom != "" {
		return custom, nil
	}
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "wardrobe"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, ".config", "wardrobe"), nil
}

// Paths groups the standard files and subdirectories under ~/.config/wardrobe.
type Paths struct {
	Root           string
	ItemsFile      string
	OutfitsDir     string
	ExportsDir     string
	Current        string
	AvatarConfig   string
	AvatarCacheDir string
}

// ResolvePaths computes standard wardrobe directories and ensures they can be created.
func ResolvePaths() (*Paths, error) {
	root, err := Dir()
	if err != nil {
		return nil, err
	}
	return &Paths{
		Root:           root,
		ItemsFile:      filepath.Join(root, "items.json"),
		OutfitsDir:     filepath.Join(root, "outfits"),
		ExportsDir:     filepath.Join(root, "exports"),
		Current:        filepath.Join(root, "current.json"),
		AvatarConfig:   filepath.Join(root, "avatar.json"),
		AvatarCacheDir: filepath.Join(root, "cache", "avatars"),
	}, nil
}
