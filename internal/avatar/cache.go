package avatar

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/standard-librarian/wardrobe/internal/model"
)

// CacheEntry describes a cached 3D avatar PNG stored in ~/.config/wardrobe/cache/avatars/.
type CacheEntry struct {
	Key         string                `json:"key"`
	PNGPath     string                `json:"png_path"`
	Preset      string                `json:"preset,omitempty"`
	RefImage    string                `json:"ref_image,omitempty"`
	RefHash     string                `json:"ref_hash,omitempty"`
	Source      string                `json:"source"` // "gemini-api" or "import"
	Model       string                `json:"model,omitempty"`
	Style       string                `json:"style,omitempty"`
	OutfitSlots map[model.Slot]string `json:"outfit_slots,omitempty"`
	Prompt      string                `json:"prompt,omitempty"`
	Width       int                   `json:"width,omitempty"`
	Height      int                   `json:"height,omitempty"`
	CreatedAt   time.Time             `json:"created_at"`
}

// CacheKey computes a deterministic 16-char hex cache key from the reference image contents,
// resolved outfit items across all slots, and style hint.
func CacheKey(refPath string, items map[model.Slot]model.Item, style string) (key string, refHash string, err error) {
	refHash = "no-ref"
	if strings.TrimSpace(refPath) != "" {
		refHash, err = hashFileSHA256(refPath)
		if err != nil {
			return "", "", fmt.Errorf("hash reference image %q: %w", refPath, err)
		}
	}

	h := sha256.New()
	fmt.Fprintf(h, "v1|ref=%s|style=%s\n", refHash, strings.TrimSpace(style))
	for _, slot := range model.AllSlots {
		it := items[slot]
		fmt.Fprintf(h, "%s=%s|%s|%s|%s|%s\n",
			slot,
			strings.TrimSpace(it.ID),
			strings.TrimSpace(it.Name),
			strings.TrimSpace(it.Style),
			strings.ToUpper(strings.TrimSpace(it.Color)),
			strings.ToUpper(strings.TrimSpace(it.Accent)),
		)
	}
	sum := hex.EncodeToString(h.Sum(nil))
	return sum[:16], refHash, nil
}

// Lookup checks whether a cached PNG exists for key inside cacheDir.
func Lookup(cacheDir, key string) (string, *CacheEntry, bool) {
	if strings.TrimSpace(cacheDir) == "" || strings.TrimSpace(key) == "" {
		return "", nil, false
	}
	pngPath := filepath.Join(cacheDir, key+".png")
	if _, err := os.Stat(pngPath); err != nil {
		return "", nil, false
	}
	metaPath := filepath.Join(cacheDir, key+".json")
	var meta CacheEntry
	if data, err := os.ReadFile(metaPath); err == nil {
		_ = json.Unmarshal(data, &meta)
	}
	meta.Key = key
	meta.PNGPath = pngPath
	return pngPath, &meta, true
}

// ImportFile validates an existing PNG/JPEG/GIF file on disk and stores a normalized PNG
// into cacheDir under key, along with its JSON metadata sidecar.
func ImportFile(cacheDir, key, srcPath string, meta CacheEntry) (string, error) {
	data, err := os.ReadFile(srcPath)
	if err != nil {
		return "", fmt.Errorf("read avatar image %q: %w", srcPath, err)
	}
	return SaveImageBytes(cacheDir, key, data, meta)
}

// SaveImageBytes validates raw PNG/JPEG/GIF bytes, normalizes to PNG, and saves to cacheDir.
func SaveImageBytes(cacheDir, key string, data []byte, meta CacheEntry) (string, error) {
	if strings.TrimSpace(key) == "" {
		return "", errors.New("cache key is required")
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("decode image: %w", err)
	}

	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return "", fmt.Errorf("create avatar cache dir: %w", err)
	}

	pngPath := filepath.Join(cacheDir, key+".png")
	tmpPNG := pngPath + ".tmp"
	fh, err := os.Create(tmpPNG)
	if err != nil {
		return "", fmt.Errorf("create cached png: %w", err)
	}
	if err := png.Encode(fh, img); err != nil {
		_ = fh.Close()
		_ = os.Remove(tmpPNG)
		return "", fmt.Errorf("encode cached png: %w", err)
	}
	if err := fh.Close(); err != nil {
		_ = os.Remove(tmpPNG)
		return "", fmt.Errorf("close cached png: %w", err)
	}
	if err := os.Rename(tmpPNG, pngPath); err != nil {
		_ = os.Remove(tmpPNG)
		return "", fmt.Errorf("commit cached png: %w", err)
	}

	meta.Key = key
	meta.PNGPath = pngPath
	meta.Width = img.Bounds().Dx()
	meta.Height = img.Bounds().Dy()
	if meta.CreatedAt.IsZero() {
		meta.CreatedAt = time.Now().UTC()
	}

	raw, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return pngPath, err
	}
	raw = append(raw, '\n')
	if err := os.WriteFile(filepath.Join(cacheDir, key+".json"), raw, 0o644); err != nil {
		return pngPath, fmt.Errorf("write cache metadata: %w", err)
	}
	return pngPath, nil
}

// ListCache returns all cached avatar entries sorted newest-first.
func ListCache(cacheDir string) ([]CacheEntry, error) {
	entries, err := os.ReadDir(cacheDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var out []CacheEntry
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".png") {
			continue
		}
		key := strings.TrimSuffix(e.Name(), ".png")
		if _, meta, ok := Lookup(cacheDir, key); ok && meta != nil {
			out = append(out, *meta)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out, nil
}

// ClearCache removes all cached avatar PNGs and metadata JSON files from cacheDir.
func ClearCache(cacheDir string) (int, error) {
	entries, err := os.ReadDir(cacheDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return 0, nil
		}
		return 0, err
	}
	removed := 0
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasSuffix(name, ".png") || strings.HasSuffix(name, ".json") {
			if err := os.Remove(filepath.Join(cacheDir, name)); err == nil && strings.HasSuffix(name, ".png") {
				removed++
			}
		}
	}
	return removed, nil
}

func hashFileSHA256(path string) (string, error) {
	fh, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer fh.Close()
	h := sha256.New()
	if _, err := io.Copy(h, fh); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
