package avatar

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/standard-librarian/wardrobe/internal/catalog"
	"github.com/standard-librarian/wardrobe/internal/model"
)

func makeTestPNG(t *testing.T, w, h int, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode test png: %v", err)
	}
	return buf.Bytes()
}

func sampleItems() map[model.Slot]model.Item {
	items := map[model.Slot]model.Item{}
	for _, it := range catalog.DefaultItems() {
		if _, ok := items[it.Slot]; !ok {
			items[it.Slot] = it
		}
	}
	return items
}

func TestCacheKeyDeterminismAndInvalidation(t *testing.T) {
	tmp := t.TempDir()
	ref1 := filepath.Join(tmp, "ref1.png")
	ref2 := filepath.Join(tmp, "ref2.png")
	if err := os.WriteFile(ref1, makeTestPNG(t, 16, 16, color.RGBA{10, 20, 30, 255}), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ref2, makeTestPNG(t, 16, 16, color.RGBA{40, 50, 60, 255}), 0o644); err != nil {
		t.Fatal(err)
	}

	items := sampleItems()
	k1, h1, err := CacheKey(ref1, items, DefaultStyle)
	if err != nil {
		t.Fatalf("CacheKey(ref1): %v", err)
	}
	k1Repeat, h1Repeat, err := CacheKey(ref1, items, DefaultStyle)
	if err != nil {
		t.Fatalf("CacheKey(ref1) repeat: %v", err)
	}
	if k1 != k1Repeat || h1 != h1Repeat || len(k1) != 16 {
		t.Fatalf("expected deterministic 16-char key: got %q vs %q", k1, k1Repeat)
	}

	// Changing reference image bytes invalidates key.
	k2, _, err := CacheKey(ref2, items, DefaultStyle)
	if err != nil {
		t.Fatalf("CacheKey(ref2): %v", err)
	}
	if k1 == k2 {
		t.Fatalf("expected different cache key when reference image changes")
	}

	// Changing an outfit item invalidates key.
	items2 := sampleItems()
	top := items2[model.SlotTop]
	top.ID = "jacket-black"
	top.Name = "Black Tech Jacket"
	items2[model.SlotTop] = top
	k3, _, err := CacheKey(ref1, items2, DefaultStyle)
	if err != nil {
		t.Fatalf("CacheKey(items2): %v", err)
	}
	if k1 == k3 {
		t.Fatalf("expected different cache key when outfit changes")
	}
}

func TestCacheImportLookupListClear(t *testing.T) {
	tmp := t.TempDir()
	cacheDir := filepath.Join(tmp, "cache")
	srcPNG := filepath.Join(tmp, "generated.png")
	if err := os.WriteFile(srcPNG, makeTestPNG(t, 64, 64, color.RGBA{0, 180, 255, 255}), 0o644); err != nil {
		t.Fatal(err)
	}

	items := sampleItems()
	key, refHash, err := CacheKey("", items, DefaultStyle)
	if err != nil {
		t.Fatal(err)
	}

	if _, _, ok := Lookup(cacheDir, key); ok {
		t.Fatal("expected cache miss before import")
	}

	savedPath, err := ImportFile(cacheDir, key, srcPNG, CacheEntry{
		Preset:  "casual",
		RefHash: refHash,
		Source:  "import",
	})
	if err != nil {
		t.Fatalf("ImportFile: %v", err)
	}

	gotPath, meta, ok := Lookup(cacheDir, key)
	if !ok || gotPath != savedPath || meta == nil {
		t.Fatalf("Lookup failed after import: ok=%v path=%q meta=%+v", ok, gotPath, meta)
	}
	if meta.Width != 64 || meta.Height != 64 || meta.Source != "import" || meta.Preset != "casual" {
		t.Fatalf("unexpected cache metadata: %+v", meta)
	}

	list, err := ListCache(cacheDir)
	if err != nil || len(list) != 1 {
		t.Fatalf("ListCache expected 1 item, got %d (err=%v)", len(list), err)
	}

	removed, err := ClearCache(cacheDir)
	if err != nil || removed != 1 {
		t.Fatalf("ClearCache expected 1 removed, got %d (err=%v)", removed, err)
	}
	if _, _, ok := Lookup(cacheDir, key); ok {
		t.Fatal("expected cache miss after clear")
	}
}

func TestBuildPrompt(t *testing.T) {
	items := sampleItems()
	prompt := BuildPrompt(items, "/tmp/reference_avatar.png", "")
	for _, want := range []string{
		"reference_avatar.png",
		"3D Pixar-style",
		items[model.SlotTop].Name,
		items[model.SlotBottom].Name,
		items[model.SlotShoes].Name,
		"Square 1:1",
	} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("prompt missing %q:\n%s", want, prompt)
		}
	}
}

func TestGeminiClientGenerateOfficialContract(t *testing.T) {
	tmp := t.TempDir()
	refPNG := filepath.Join(tmp, "ref.png")
	if err := os.WriteFile(refPNG, makeTestPNG(t, 32, 32, color.RGBA{255, 0, 0, 255}), 0o644); err != nil {
		t.Fatal(err)
	}
	wantOut := makeTestPNG(t, 48, 48, color.RGBA{0, 255, 128, 255})

	var gotKey string
	var gotPath string
	var gotReq geminiRequest

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("x-goog-api-key")
		gotPath = r.URL.Path
		if err := json.NewDecoder(r.Body).Decode(&gotReq); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"candidates": []any{
				map[string]any{
					"content": map[string]any{
						"parts": []any{
							map[string]any{"text": "Generated avatar"},
							map[string]any{
								"inlineData": map[string]any{
									"mimeType": "image/png",
									"data":     base64.StdEncoding.EncodeToString(wantOut),
								},
							},
						},
					},
				},
			},
		})
	}))
	defer srv.Close()

	client := &GeminiClient{
		APIKey:     "test-official-key",
		Model:      DefaultGeminiModel,
		BaseURL:    srv.URL,
		HTTPClient: srv.Client(),
	}

	gotBytes, err := client.Generate(context.Background(), "Dress character in navy hoodie", refPNG)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if !bytes.Equal(gotBytes, wantOut) {
		t.Fatalf("returned image bytes mismatch (%d vs %d)", len(gotBytes), len(wantOut))
	}
	if gotKey != "test-official-key" {
		t.Fatalf("expected x-goog-api-key header, got %q", gotKey)
	}
	if !strings.HasSuffix(gotPath, "/models/"+DefaultGeminiModel+":generateContent") {
		t.Fatalf("unexpected endpoint path: %q", gotPath)
	}
	if len(gotReq.Contents) != 1 || len(gotReq.Contents[0].Parts) != 2 || gotReq.Contents[0].Parts[1].InlineData == nil {
		t.Fatalf("expected text + inline_data reference image parts: %+v", gotReq)
	}
}

func TestGeminiClientMissingAPIKey(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("GOOGLE_API_KEY", "")
	_, err := NewGeminiClient("", "")
	if !errors.Is(err, ErrMissingAPIKey) {
		t.Fatalf("expected ErrMissingAPIKey, got %v", err)
	}
}
