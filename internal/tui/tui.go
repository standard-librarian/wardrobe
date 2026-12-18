package tui

import (
	"context"
	"errors"
	"fmt"
	"image"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/standard-librarian/wardrobe/internal/avatar"
	"github.com/standard-librarian/wardrobe/internal/catalog"
	"github.com/standard-librarian/wardrobe/internal/model"
	"github.com/standard-librarian/wardrobe/internal/sprite"
)

// Option configures optional TUI runtime settings.
type Option func(*studioOptions)

type studioOptions struct {
	refPath string
}

// WithRef sets an explicit reference 3D avatar image path for the TUI session.
func WithRef(path string) Option {
	return func(o *studioOptions) {
		o.refPath = strings.TrimSpace(path)
	}
}

type previewKind int

const (
	previewSprite previewKind = iota
	previewCached3D
	previewRef3D
)

type generateResultMsg struct {
	cacheKey string
	pngPath  string
	err      error
}

type studioModel struct {
	store      *catalog.Store
	slots      []model.Slot
	bySlot     map[model.Slot][]model.Item
	outfit     model.Outfit
	presets    []model.Outfit
	presetIdx  int
	cursor     int
	saving     bool
	saveInput  string
	statusMsg  string
	exportPath string

	avatarCfg   avatar.Config
	refPath     string
	refImg      image.Image
	showRefMode bool
	generating  bool

	previewImg   image.Image
	previewKind  previewKind
	cacheKey     string
	cachedPath   string
	windowWidth  int
	windowHeight int
}

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#38BDF8")).
			Padding(0, 1)

	paneStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#334155")).
			Padding(1, 2)

	selectedRowStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#0F172A")).
				Background(lipgloss.Color("#38BDF8")).
				Padding(0, 1)

	normalRowStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E2E8F0")).
			Padding(0, 1)

	dimStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#94A3B8"))

	statusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#34D399")).
			Bold(true)

	badgeCachedStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#0F172A")).
				Background(lipgloss.Color("#34D399")).
				Padding(0, 1)

	badgeRefStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#0F172A")).
			Background(lipgloss.Color("#38BDF8")).
			Padding(0, 1)

	badgeFallbackStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#0F172A")).
				Background(lipgloss.Color("#FBBF24")).
				Padding(0, 1)
)

// Run launches the interactive Bubble Tea wardrobe studio.
func Run(st *catalog.Store, opts ...Option) error {
	m, err := newStudioModel(st, opts...)
	if err != nil {
		return err
	}
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err = p.Run()
	return err
}

func newStudioModel(st *catalog.Store, opts ...Option) (*studioModel, error) {
	var cfgOpts studioOptions
	for _, opt := range opts {
		if opt != nil {
			opt(&cfgOpts)
		}
	}

	items, err := st.LoadItems()
	if err != nil {
		return nil, err
	}
	bySlot := map[model.Slot][]model.Item{}
	for _, it := range items {
		bySlot[it.Slot] = append(bySlot[it.Slot], it)
	}
	cur, err := st.LoadCurrent()
	if err != nil {
		cur = &model.Outfit{Name: "current", Slots: map[model.Slot]string{}}
	}
	presets, _ := st.ListOutfits()

	avatarCfg, _ := avatar.LoadConfig(st.Paths.AvatarConfig)
	refPath, _ := avatar.ResolveRef(cfgOpts.refPath, avatarCfg, false)

	var refImg image.Image
	if refPath != "" {
		if img, err := LoadImageFile(refPath); err == nil {
			refImg = img
		}
	}

	m := &studioModel{
		store:     st,
		slots:     model.AllSlots,
		bySlot:    bySlot,
		outfit:    *cur,
		presets:   presets,
		presetIdx: -1,
		avatarCfg: avatarCfg,
		refPath:   refPath,
		refImg:    refImg,
		statusMsg: "Arrows/hjkl style • p preset • r random • v ref/outfit • g gen 3D • e export • q quit",
	}
	m.refreshPreview()
	return m, nil
}

func (m *studioModel) Init() tea.Cmd { return nil }

func (m *studioModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.windowWidth = msg.Width
		m.windowHeight = msg.Height
		return m, nil
	case generateResultMsg:
		m.generating = false
		if msg.err != nil {
			if errors.Is(msg.err, avatar.ErrMissingAPIKey) {
				m.statusMsg = "No GEMINI_API_KEY. Use `wardrobe avatar prompt` + `wardrobe avatar import --file <png>` (subscription-safe)."
			} else {
				m.statusMsg = fmt.Sprintf("Generate failed: %v", msg.err)
			}
			return m, nil
		}
		m.refreshPreview()
		m.statusMsg = fmt.Sprintf("Cached 3D avatar [%s] -> %s", msg.cacheKey, filepath.Base(msg.pngPath))
		return m, nil
	case tea.KeyMsg:
		if m.saving {
			return m.handleSaveInput(msg)
		}
		switch msg.String() {
		case "ctrl+c", "q":
			_ = m.store.SaveCurrent(m.outfit)
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			} else {
				m.cursor = len(m.slots) - 1
			}
		case "down", "j":
			m.cursor = (m.cursor + 1) % len(m.slots)
		case "left", "h":
			m.cycleCurrentSlot(-1)
		case "right", "l", "enter", " ":
			m.cycleCurrentSlot(1)
		case "p":
			m.cyclePreset()
		case "r":
			m.randomize()
		case "v":
			m.toggleRefPreview()
		case "g":
			if m.generating {
				m.statusMsg = "Already generating 3D avatar..."
				return m, nil
			}
			return m, m.triggerGenerate()
		case "s":
			m.saving = true
			m.saveInput = ""
			m.statusMsg = "Enter preset name and press Enter (Esc to cancel):"
		case "e":
			m.exportCurrent()
		}
	}
	return m, nil
}

func (m *studioModel) refreshPreview() {
	resolved, err := m.store.ResolveOutfitItems(&m.outfit)
	if err != nil {
		return
	}

	style := avatar.EffectiveStyle(m.avatarCfg, "")
	key, _, err := avatar.CacheKey(m.refPath, resolved, style)
	m.cacheKey = ""
	m.cachedPath = ""
	if err == nil {
		m.cacheKey = key
		if pngPath, _, ok := avatar.Lookup(m.store.Paths.AvatarCacheDir, key); ok {
			m.cachedPath = pngPath
		}
	}

	if m.showRefMode && m.refImg != nil {
		m.previewImg = m.refImg
		m.previewKind = previewRef3D
		return
	}

	if m.cachedPath != "" {
		if img, err := LoadImageFile(m.cachedPath); err == nil {
			m.previewImg = img
			m.previewKind = previewCached3D
			return
		}
	}

	// Graceful fallback: render crisp 2D sprite image through the same aspect-preserving half-block renderer.
	if img, err := sprite.ComposeImage(resolved, 256); err == nil {
		m.previewImg = img
		m.previewKind = previewSprite
	}
}

func (m *studioModel) toggleRefPreview() {
	if m.refImg == nil {
		m.statusMsg = "No reference avatar configured. Run `wardrobe avatar set-ref <path.png>`."
		return
	}
	m.showRefMode = !m.showRefMode
	m.refreshPreview()
	if m.showRefMode {
		m.statusMsg = fmt.Sprintf("Previewing reference avatar: %s", filepath.Base(m.refPath))
	} else {
		m.statusMsg = "Previewing active outfit"
	}
}

func (m *studioModel) triggerGenerate() tea.Cmd {
	if avatar.ResolveAPIKey() == "" {
		m.statusMsg = "No GEMINI_API_KEY set. Subscription-safe: run `wardrobe avatar prompt` then `wardrobe avatar import --file <png>`."
		return nil
	}
	resolved, err := m.store.ResolveOutfitItems(&m.outfit)
	if err != nil {
		m.statusMsg = fmt.Sprintf("Generate error: %v", err)
		return nil
	}
	style := avatar.EffectiveStyle(m.avatarCfg, "")
	modelName := avatar.EffectiveModel(m.avatarCfg, "")
	refPath := m.refPath
	cacheDir := m.store.Paths.AvatarCacheDir
	outfitCopy := m.outfit

	m.generating = true
	m.statusMsg = fmt.Sprintf("Generating 3D avatar via official Gemini API (%s)...", modelName)

	return func() tea.Msg {
		key, refHash, err := avatar.CacheKey(refPath, resolved, style)
		if err != nil {
			return generateResultMsg{err: err}
		}
		prompt := avatar.BuildPrompt(resolved, refPath, style)
		client, err := avatar.NewGeminiClient("", modelName)
		if err != nil {
			return generateResultMsg{err: err}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		imgBytes, err := client.Generate(ctx, prompt, refPath)
		if err != nil {
			return generateResultMsg{err: err}
		}
		saved, err := avatar.SaveImageBytes(cacheDir, key, imgBytes, avatar.CacheEntry{
			Preset:      outfitCopy.Name,
			RefImage:    refPath,
			RefHash:     refHash,
			Source:      "gemini-api",
			Model:       modelName,
			Style:       style,
			OutfitSlots: outfitCopy.Slots,
			Prompt:      prompt,
		})
		if err != nil {
			return generateResultMsg{err: err}
		}
		return generateResultMsg{cacheKey: key, pngPath: saved}
	}
}

func (m *studioModel) handleSaveInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEsc:
		m.saving = false
		m.saveInput = ""
		m.statusMsg = "Save cancelled."
	case tea.KeyEnter:
		name := strings.TrimSpace(m.saveInput)
		m.saving = false
		m.saveInput = ""
		if name == "" {
			m.statusMsg = "Preset name cannot be empty."
			return m, nil
		}
		toSave := m.outfit
		toSave.Name = name
		if err := m.store.SaveOutfit(toSave); err != nil {
			m.statusMsg = fmt.Sprintf("Save failed: %v", err)
			return m, nil
		}
		_ = m.store.SaveCurrent(m.outfit)
		m.presets, _ = m.store.ListOutfits()
		m.statusMsg = fmt.Sprintf("Saved preset %q -> outfits/%s.json", name, name)
	case tea.KeyBackspace:
		if len(m.saveInput) > 0 {
			m.saveInput = m.saveInput[:len(m.saveInput)-1]
		}
	default:
		if msg.Type == tea.KeyRunes {
			m.saveInput += string(msg.Runes)
		}
	}
	return m, nil
}

func (m *studioModel) cycleCurrentSlot(delta int) {
	slot := m.slots[m.cursor]
	opts := m.bySlot[slot]
	if len(opts) == 0 {
		return
	}
	curID := m.outfit.Slots[slot]
	idx := 0
	for i, it := range opts {
		if it.ID == curID {
			idx = i
			break
		}
	}
	next := (idx + delta + len(opts)) % len(opts)
	m.outfit.Slots[slot] = opts[next].ID
	_ = m.store.SaveCurrent(m.outfit)
	m.showRefMode = false
	m.refreshPreview()
	m.statusMsg = fmt.Sprintf("%s -> %s", slot, opts[next].Name)
}

func (m *studioModel) cyclePreset() {
	if len(m.presets) == 0 {
		m.statusMsg = "No saved presets yet. Press 's' to save one."
		return
	}
	m.presetIdx = (m.presetIdx + 1) % len(m.presets)
	p := m.presets[m.presetIdx]
	m.outfit.Slots = make(map[model.Slot]string, len(p.Slots))
	for k, v := range p.Slots {
		m.outfit.Slots[k] = v
	}
	_ = m.store.SaveCurrent(m.outfit)
	m.showRefMode = false
	m.refreshPreview()
	m.statusMsg = fmt.Sprintf("Loaded preset %q", p.Name)
}

func (m *studioModel) randomize() {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	for _, slot := range m.slots {
		opts := m.bySlot[slot]
		if len(opts) > 0 {
			m.outfit.Slots[slot] = opts[rng.Intn(len(opts))].ID
		}
	}
	_ = m.store.SaveCurrent(m.outfit)
	m.showRefMode = false
	m.refreshPreview()
	m.statusMsg = "Randomized outfit!"
}

func (m *studioModel) exportCurrent() {
	resolved, err := m.store.ResolveOutfitItems(&m.outfit)
	if err != nil {
		m.statusMsg = fmt.Sprintf("Export error: %v", err)
		return
	}
	outPath := filepath.Join(m.store.Paths.ExportsDir, "current.png")
	fh, err := os.Create(outPath)
	if err != nil {
		m.statusMsg = fmt.Sprintf("Export error: %v", err)
		return
	}
	var srcLabel string
	if m.cachedPath != "" {
		err = sprite.RenderCachedAvatarPNG(fh, m.cachedPath, 256)
		srcLabel = "3D cached avatar"
	} else {
		err = sprite.RenderPNG(fh, resolved, 256)
		srcLabel = "2D sprite"
	}
	_ = fh.Close()
	if err != nil {
		m.statusMsg = fmt.Sprintf("Export error: %v", err)
		return
	}
	m.exportPath = outPath
	m.statusMsg = fmt.Sprintf("Exported %s -> %s", srcLabel, outPath)
}

func (m *studioModel) previewDimensions() (cols, rows int) {
	cols, rows = 28, 14 // 28x28 square half-block pixels (1:1 aspect ratio)
	if m.windowWidth > 0 {
		availW := m.windowWidth - 58
		if availW < 18 {
			availW = 18
		}
		if availW < cols {
			cols = availW
		} else if availW >= 36 {
			cols = 32
		}
	}
	if m.windowHeight > 0 {
		availH := m.windowHeight - 13
		if availH < 9 {
			availH = 9
		}
		if availH < rows {
			rows = availH
		} else if availH >= 18 && cols >= 32 {
			rows = 16
		}
	}
	// Keep square bounds (cols == rows*2) so 1:1 avatars fill cleanly without distortion.
	if cols > rows*2 {
		cols = rows * 2
	} else {
		rows = cols / 2
		if rows < 6 {
			rows = 6
		}
	}
	return cols, rows
}

func (m *studioModel) View() string {
	var left strings.Builder
	left.WriteString(titleStyle.Render("WARDROBE STUDIO") + "\n\n")

	resolved, _ := m.store.ResolveOutfitItems(&m.outfit)
	for i, slot := range m.slots {
		it := resolved[slot]
		swatch := lipgloss.NewStyle().Foreground(lipgloss.Color(hexSafe(it.Color))).Render("██")
		label := fmt.Sprintf("%-11s %s %-22s", strings.ToUpper(string(slot)), swatch, it.Name)
		if i == m.cursor {
			left.WriteString(selectedRowStyle.Render("▸ "+label+" ◂") + "\n")
		} else {
			left.WriteString(normalRowStyle.Render("  "+label) + "\n")
		}
	}

	left.WriteString("\n")
	if m.refPath != "" {
		left.WriteString(dimStyle.Render("  Ref:   "+filepath.Base(m.refPath)) + "\n")
	} else {
		left.WriteString(dimStyle.Render("  Ref:   (none — `wardrobe avatar set-ref <png>`)") + "\n")
	}
	if m.cacheKey != "" {
		cacheState := "miss"
		if m.cachedPath != "" {
			cacheState = "hit"
		}
		left.WriteString(dimStyle.Render(fmt.Sprintf("  Cache: %s (%s)", m.cacheKey, cacheState)) + "\n")
	}

	if m.saving {
		left.WriteString("\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("#FBBF24")).Bold(true).
			Render("Save preset as: "+m.saveInput+"▌") + "\n")
	}

	// Right pane: aspect-ratio-true half-block rendering of cached 3D avatar (or fallback sprite)
	cols, rows := m.previewDimensions()
	preview := m.renderPreviewPane(resolved, cols, rows)
	rightWidth := cols + 6
	if rightWidth < 34 {
		rightWidth = 34
	}
	right := paneStyle.Width(rightWidth).Render(preview)
	leftPane := paneStyle.Width(48).Render(left.String())

	body := lipgloss.JoinHorizontal(lipgloss.Top, leftPane, "  ", right)
	footer := "\n" + statusStyle.Render("● "+m.statusMsg) + "\n" +
		dimStyle.Render("  ↑/↓ slot • ←/→ item • p preset • r random • v ref/outfit • g gen 3D • s save • e export • q quit")

	return "\n" + body + footer + "\n"
}

func (m *studioModel) renderPreviewPane(items map[model.Slot]model.Item, cols, rows int) string {
	var badge string
	switch m.previewKind {
	case previewCached3D:
		badge = badgeCachedStyle.Render("3D AVATAR • CACHED")
	case previewRef3D:
		badge = badgeRefStyle.Render("3D REFERENCE")
	default:
		badge = badgeFallbackStyle.Render("2D FALLBACK")
	}

	art := ""
	if m.previewImg != nil {
		art = RenderHalfBlock(m.previewImg, cols, rows)
	}

	lines := []string{
		titleStyle.Render("AVATAR PREVIEW") + " " + badge,
		"",
		art,
		"",
		dimStyle.Render("Acc: " + items[model.SlotAccessory].Name + "  •  BG: " + items[model.SlotBackground].Name),
	}
	return strings.Join(lines, "\n")
}

func hexSafe(s string) string {
	if strings.HasPrefix(s, "#") && len(s) == 7 {
		return s
	}
	return "#94A3B8"
}
