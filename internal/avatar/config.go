package avatar

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	// DefaultStyle is the default 3D rendering aesthetic used for prompt generation.
	DefaultStyle = "3D Pixar-style stylized full-body character render"
)

// Config persists the user's reference avatar settings in ~/.config/wardrobe/avatar.json.
// No credentials, OAuth tokens, or API keys are ever stored here.
type Config struct {
	RefImage  string    `json:"ref_image,omitempty"`
	Model     string    `json:"model,omitempty"`
	Style     string    `json:"style,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

// LoadConfig reads avatar.json if it exists; returns an empty zero Config when absent.
func LoadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Config{}, nil
		}
		return Config{}, fmt.Errorf("read avatar config: %w", err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse avatar config: %w", err)
	}
	return cfg, nil
}

// SaveConfig writes avatar.json atomically with 0644 permissions.
func SaveConfig(path string, cfg Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	cfg.UpdatedAt = time.Now().UTC()
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	return os.WriteFile(path, raw, 0o644)
}

// ResolveRef resolves the effective reference image path using precedence:
//  1. explicit --ref flag value
//  2. WARDROBE_AVATAR_REF environment variable
//  3. persisted avatar.json ref_image
//
// When a non-empty path is found via flag or env, it is expanded and verified to exist.
// If only a saved config path is present and missing on disk, it returns empty without error
// unless requireExist is true.
func ResolveRef(flagRef string, cfg Config, requireExist bool) (string, error) {
	explicit := true
	raw := strings.TrimSpace(flagRef)
	if raw == "" {
		raw = strings.TrimSpace(os.Getenv("WARDROBE_AVATAR_REF"))
	}
	if raw == "" {
		explicit = false
		raw = strings.TrimSpace(cfg.RefImage)
	}
	if raw == "" {
		return "", nil
	}

	resolved, err := ExpandAbsPath(raw)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(resolved)
	if err != nil {
		if explicit || requireExist {
			return "", fmt.Errorf("reference image not found at %q: %w", resolved, err)
		}
		return "", nil
	}
	if info.IsDir() {
		return "", fmt.Errorf("reference image path %q is a directory", resolved)
	}
	return resolved, nil
}

// ExpandAbsPath expands a leading ~/ and converts path to an absolute clean path.
func ExpandAbsPath(p string) (string, error) {
	p = strings.TrimSpace(p)
	if p == "" {
		return "", nil
	}
	if strings.HasPrefix(p, "~/") || p == "~" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve home dir: %w", err)
		}
		if p == "~" {
			p = home
		} else {
			p = filepath.Join(home, p[2:])
		}
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", fmt.Errorf("resolve absolute path for %q: %w", p, err)
	}
	return filepath.Clean(abs), nil
}

// EffectiveStyle returns the configured style or DefaultStyle.
func EffectiveStyle(cfg Config, override string) string {
	if s := strings.TrimSpace(override); s != "" {
		return s
	}
	if s := strings.TrimSpace(cfg.Style); s != "" {
		return s
	}
	return DefaultStyle
}

// EffectiveModel returns the official Gemini image model to use.
func EffectiveModel(cfg Config, flagModel string) string {
	if m := strings.TrimSpace(flagModel); m != "" {
		return m
	}
	if m := strings.TrimSpace(os.Getenv("WARDROBE_GEMINI_MODEL")); m != "" {
		return m
	}
	if m := strings.TrimSpace(cfg.Model); m != "" {
		return m
	}
	return DefaultGeminiModel
}
