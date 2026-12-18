package tui

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/standard-librarian/wardrobe/internal/catalog"
	"github.com/standard-librarian/wardrobe/internal/model"
	"github.com/standard-librarian/wardrobe/internal/sprite"
)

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
)

// Run launches the interactive Bubble Tea wardrobe studio.
func Run(st *catalog.Store) error {
	m, err := newStudioModel(st)
	if err != nil {
		return err
	}
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err = p.Run()
	return err
}

func newStudioModel(st *catalog.Store) (*studioModel, error) {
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

	return &studioModel{
		store:     st,
		slots:     model.AllSlots,
		bySlot:    bySlot,
		outfit:    *cur,
		presets:   presets,
		presetIdx: -1,
		statusMsg: "Use arrows/hjkl to style, p=preset, r=random, s=save, e=export, q=quit",
	}, nil
}

func (m *studioModel) Init() tea.Cmd { return nil }

func (m *studioModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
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
	err = sprite.RenderPNG(fh, resolved, 256)
	_ = fh.Close()
	if err != nil {
		m.statusMsg = fmt.Sprintf("Export error: %v", err)
		return
	}
	m.exportPath = outPath
	m.statusMsg = fmt.Sprintf("Exported sprite -> %s", outPath)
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

	if m.saving {
		left.WriteString("\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("#FBBF24")).Bold(true).
			Render("Save preset as: "+m.saveInput+"▌") + "\n")
	}

	// Right pane: color-swatched terminal avatar preview
	preview := renderTerminalPreview(resolved)
	right := paneStyle.Width(32).Render(preview)
	leftPane := paneStyle.Width(46).Render(left.String())

	body := lipgloss.JoinHorizontal(lipgloss.Top, leftPane, "  ", right)
	footer := "\n" + statusStyle.Render("● "+m.statusMsg) + "\n" +
		dimStyle.Render("  ↑/↓ slot  •  ←/→ item  •  p preset  •  r random  •  s save  •  e export  •  q quit")

	return "\n" + body + footer + "\n"
}

func renderTerminalPreview(items map[model.Slot]model.Item) string {
	bg := lipgloss.NewStyle().Foreground(lipgloss.Color(hexSafe(items[model.SlotBackground].Color)))
	hair := lipgloss.NewStyle().Foreground(lipgloss.Color(hexSafe(items[model.SlotHair].Color)))
	skin := lipgloss.NewStyle().Foreground(lipgloss.Color(hexSafe(items[model.SlotBase].Color)))
	top := lipgloss.NewStyle().Foreground(lipgloss.Color(hexSafe(items[model.SlotTop].Color)))
	bot := lipgloss.NewStyle().Foreground(lipgloss.Color(hexSafe(items[model.SlotBottom].Color)))
	shoe := lipgloss.NewStyle().Foreground(lipgloss.Color(hexSafe(items[model.SlotShoes].Color)))
	acc := items[model.SlotAccessory]
	accStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(hexSafe(acc.Color)))

	headTop := hair.Render("▄▄▄▄▄▄")
	if acc.Style == "cap" {
		headTop = accStyle.Render("▄▄▄▄▄▄▄")
	}
	eyesLine := skin.Render("█ ") + lipgloss.NewStyle().Foreground(lipgloss.Color("#0F172A")).Render("•  •") + skin.Render(" █")
	if acc.Style == "sunglasses" {
		eyesLine = skin.Render("█") + accStyle.Render("▀▀") + skin.Render(" ") + accStyle.Render("▀▀") + skin.Render("█")
	}

	lines := []string{
		titleStyle.Render("AVATAR PREVIEW"),
		"",
		"      " + bg.Render("░░") + " " + headTop + " " + bg.Render("░░"),
		"      " + bg.Render("░") + " " + eyesLine + " " + bg.Render("░"),
		"      " + bg.Render("░░") + " " + skin.Render("▀▄  ▄▀") + " " + bg.Render("░░"),
		"     " + top.Render("▄██████████▄"),
		"     " + top.Render("████████████"),
		"     " + top.Render("██") + " " + bot.Render("██████") + " " + top.Render("██"),
		"       " + bot.Render("██  ██"),
		"       " + bot.Render("██  ██"),
		"      " + shoe.Render("▀▀▀  ▀▀▀"),
		"",
		dimStyle.Render("Acc:  " + acc.Name),
		dimStyle.Render("BG:   " + items[model.SlotBackground].Name),
	}
	return strings.Join(lines, "\n")
}

func hexSafe(s string) string {
	if strings.HasPrefix(s, "#") && len(s) == 7 {
		return s
	}
	return "#94A3B8"
}
