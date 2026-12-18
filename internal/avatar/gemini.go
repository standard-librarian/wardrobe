package avatar

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	// DefaultGeminiModel is the official Gemini native image generation model on the Gemini API.
	DefaultGeminiModel = "gemini-2.5-flash-image"
	// DefaultGeminiBaseURL is the official Google AI Gemini REST API base URL.
	DefaultGeminiBaseURL = "https://generativelanguage.googleapis.com/v1beta"
)

// ErrMissingAPIKey is returned when no official GEMINI_API_KEY is configured.
var ErrMissingAPIKey = errors.New(
	"GEMINI_API_KEY is not set; set an official Google AI Studio API key (export GEMINI_API_KEY=...) " +
		"or use the subscription-safe workflow: `wardrobe avatar prompt` then `wardrobe avatar import --file <png>`",
)

// GeminiClient calls ONLY the official Google AI Gemini API using an explicit API key.
// It never reads or reuses Google One, Gemini CLI, browser, or Antigravity OAuth tokens.
type GeminiClient struct {
	APIKey     string
	Model      string
	BaseURL    string
	HTTPClient *http.Client
}

// ResolveAPIKey returns an official API key from GEMINI_API_KEY (or GOOGLE_API_KEY).
func ResolveAPIKey() string {
	if k := strings.TrimSpace(os.Getenv("GEMINI_API_KEY")); k != "" {
		return k
	}
	return strings.TrimSpace(os.Getenv("GOOGLE_API_KEY"))
}

// NewGeminiClient constructs a client backed by the official Gemini REST endpoint.
func NewGeminiClient(apiKey, modelName string) (*GeminiClient, error) {
	key := strings.TrimSpace(apiKey)
	if key == "" {
		key = ResolveAPIKey()
	}
	if key == "" {
		return nil, ErrMissingAPIKey
	}
	if strings.TrimSpace(modelName) == "" {
		modelName = DefaultGeminiModel
	}
	return &GeminiClient{
		APIKey:  key,
		Model:   strings.TrimSpace(modelName),
		BaseURL: DefaultGeminiBaseURL,
		HTTPClient: &http.Client{
			Timeout: 90 * time.Second,
		},
	}, nil
}

type geminiRequest struct {
	Contents         []geminiContent        `json:"contents"`
	GenerationConfig geminiGenerationConfig `json:"generationConfig"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text       string            `json:"text,omitempty"`
	InlineData *geminiInlineData `json:"inline_data,omitempty"`
}

type geminiInlineData struct {
	MimeType string `json:"mime_type"`
	Data     string `json:"data"`
}

type geminiGenerationConfig struct {
	ResponseModalities []string          `json:"responseModalities"`
	ImageConfig        *geminiImageParam `json:"imageConfig,omitempty"`
}

type geminiImageParam struct {
	AspectRatio string `json:"aspectRatio,omitempty"`
}

type geminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text            string            `json:"text,omitempty"`
				InlineDataCamel *geminiInlineResp `json:"inlineData,omitempty"`
				InlineDataSnake *geminiInlineResp `json:"inline_data,omitempty"`
			} `json:"parts"`
		} `json:"content"`
		FinishReason string `json:"finishReason,omitempty"`
	} `json:"candidates"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Status  string `json:"status"`
	} `json:"error,omitempty"`
}

type geminiInlineResp struct {
	MimeTypeCamel string `json:"mimeType,omitempty"`
	MimeTypeSnake string `json:"mime_type,omitempty"`
	Data          string `json:"data"`
}

// Generate calls the official Gemini generateContent endpoint with the outfit prompt and
// optional reference image, returning the generated image bytes.
func (c *GeminiClient) Generate(ctx context.Context, prompt, refImagePath string) ([]byte, error) {
	if strings.TrimSpace(c.APIKey) == "" {
		return nil, ErrMissingAPIKey
	}
	baseURL := strings.TrimRight(c.BaseURL, "/")
	if baseURL == "" {
		baseURL = DefaultGeminiBaseURL
	}
	modelName := strings.TrimSpace(c.Model)
	if modelName == "" {
		modelName = DefaultGeminiModel
	}
	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 90 * time.Second}
	}

	parts := []geminiPart{{Text: prompt}}
	if strings.TrimSpace(refImagePath) != "" {
		rawRef, err := os.ReadFile(refImagePath)
		if err != nil {
			return nil, fmt.Errorf("read reference image: %w", err)
		}
		parts = append(parts, geminiPart{
			InlineData: &geminiInlineData{
				MimeType: detectMimeType(refImagePath, rawRef),
				Data:     base64.StdEncoding.EncodeToString(rawRef),
			},
		})
	}

	payload := geminiRequest{
		Contents: []geminiContent{
			{
				Role:  "user",
				Parts: parts,
			},
		},
		GenerationConfig: geminiGenerationConfig{
			ResponseModalities: []string{"TEXT", "IMAGE"},
			ImageConfig: &geminiImageParam{
				AspectRatio: "1:1",
			},
		},
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal gemini request: %w", err)
	}

	endpoint := fmt.Sprintf("%s/models/%s:generateContent", baseURL, modelName)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("build gemini request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", c.APIKey)

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gemini api request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return nil, fmt.Errorf("read gemini response: %w", err)
	}

	var parsed geminiResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		if resp.StatusCode >= 400 {
			return nil, fmt.Errorf("gemini api error (HTTP %d): %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
		}
		return nil, fmt.Errorf("decode gemini response: %w", err)
	}

	if parsed.Error != nil {
		return nil, fmt.Errorf("gemini api error (%d %s): %s", parsed.Error.Code, parsed.Error.Status, parsed.Error.Message)
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("gemini api error (HTTP %d)", resp.StatusCode)
	}

	for _, cand := range parsed.Candidates {
		for _, part := range cand.Content.Parts {
			inline := part.InlineDataCamel
			if inline == nil {
				inline = part.InlineDataSnake
			}
			if inline != nil && strings.TrimSpace(inline.Data) != "" {
				imgBytes, err := base64.StdEncoding.DecodeString(inline.Data)
				if err != nil {
					return nil, fmt.Errorf("decode base64 image from gemini: %w", err)
				}
				return imgBytes, nil
			}
		}
	}

	return nil, errors.New("gemini api response did not include an image part")
}

func detectMimeType(path string, data []byte) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	case ".gif":
		return "image/gif"
	}
	if len(data) > 0 {
		if detected := http.DetectContentType(data); strings.HasPrefix(detected, "image/") {
			return detected
		}
	}
	return "image/png"
}
