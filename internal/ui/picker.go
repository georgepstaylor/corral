package ui

import (
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/georgetaylor/corral/internal/config"
	"github.com/georgetaylor/corral/internal/paths"
	"github.com/sahilm/fuzzy"
)

// RunPicker shows a Bubble Tea profile picker with the search input pinned BELOW the list (zf/fzf-ish).
// `query` pre-fills the search; if it narrows to a single profile, that profile is auto-returned.
func RunPicker(cfg config.Config, active string, query string) (chosen string, quit bool) {
	names := config.SortedNames(cfg)

	// Pre-filter when invoked as `corral use <query>`. Single match short-circuits the UI.
	if query != "" {
		filtered := fuzzyFilterNames(names, query)
		if len(filtered) == 1 {
			return filtered[0], false
		}
		if len(filtered) == 0 {
			Fail("no profiles match " + query)
			os.Exit(1)
		}
	}

	ti := textinput.New()
	ti.Prompt = "  search: "
	ti.Placeholder = "type to fuzzy-filter"
	ti.SetValue(query)
	ti.Focus()
	ti.CharLimit = 64

	m := pickerModel{
		all:      names,
		visible:  names,
		active:   active,
		profiles: cfg.Profiles,
		input:    ti,
	}
	m.applyFilter()

	final, err := tea.NewProgram(m).Run()
	if err != nil {
		Fail("picker error: " + err.Error())
		os.Exit(1)
	}
	pm := final.(pickerModel)
	return pm.chosen, pm.quit
}

type pickerModel struct {
	all      []string
	visible  []string
	cursor   int
	input    textinput.Model
	active   string
	profiles map[string]config.ProfileMeta
	chosen   string
	quit     bool
}

func (m pickerModel) Init() tea.Cmd { return textinput.Blink }

func (m pickerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.quit = true
			return m, tea.Quit
		case "enter":
			if len(m.visible) == 0 {
				return m, nil
			}
			m.chosen = m.visible[m.cursor]
			return m, tea.Quit
		case "up", "ctrl+p":
			if m.cursor > 0 {
				m.cursor--
			}
			return m, nil
		case "down", "ctrl+n":
			if m.cursor < len(m.visible)-1 {
				m.cursor++
			}
			return m, nil
		}
	}

	prev := m.input.Value()
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	if m.input.Value() != prev {
		m.applyFilter()
	}
	return m, cmd
}

func (m *pickerModel) applyFilter() {
	q := strings.TrimSpace(m.input.Value())
	if q == "" {
		m.visible = m.all
	} else {
		m.visible = fuzzyFilterNames(m.all, q)
	}
	if m.cursor >= len(m.visible) {
		m.cursor = max0(len(m.visible) - 1)
	}
}

func max0(n int) int {
	if n < 0 {
		return 0
	}
	return n
}

func (m pickerModel) View() string {
	title := lipgloss.NewStyle().
		Foreground(ColorWhite).Background(ColorAccent).Padding(0, 1).Bold(true).
		Render("Switch Cloudflare profile")

	var rows []string
	if len(m.visible) == 0 {
		rows = append(rows, StyleMuted.Render("  no matches"))
	}
	for i, n := range m.visible {
		rows = append(rows, renderPickerRow(n, m.active, m.profiles[n], i == m.cursor))
	}

	help := StyleMuted.Render("  ↑/↓ select · enter pick · esc quit")

	return "\n" + title + "\n\n" +
		strings.Join(rows, "\n") + "\n\n" +
		m.input.View() + "\n" +
		help + "\n"
}

func renderPickerRow(name, active string, meta config.ProfileMeta, selected bool) string {
	indicator := "  "
	if selected {
		indicator = StyleAccent2.Render("▸ ")
	}
	left := name
	if name == active {
		left = StyleBold.Render(name)
	}
	notes := profileNotes(name, active, meta)
	right := ""
	if len(notes) > 0 {
		right = "  " + StyleMuted.Render("("+strings.Join(notes, " · ")+")")
	}
	row := indicator + left + right
	if selected {
		return lipgloss.NewStyle().Foreground(ColorAccent).Render(row)
	}
	return row
}

func profileNotes(name, active string, meta config.ProfileMeta) []string {
	var notes []string
	if name == active {
		notes = append(notes, "active")
	}
	if meta.AccountID != "" {
		id := meta.AccountID
		if len(id) > 8 {
			id = id[:8] + "…"
		}
		notes = append(notes, "account: "+id)
	}
	if _, err := os.Stat(paths.Profile(name)); os.IsNotExist(err) {
		notes = append(notes, "no credentials — will login")
	}
	return notes
}

// fuzzyFilterNames returns names matching query in fzf-style score order, with a
// case-insensitive substring fallback so partial words still hit when fuzzy whiffs.
func fuzzyFilterNames(names []string, query string) []string {
	matches := fuzzy.Find(query, names)
	if len(matches) == 0 {
		q := strings.ToLower(query)
		out := make([]string, 0, len(names))
		for _, n := range names {
			if strings.Contains(strings.ToLower(n), q) {
				out = append(out, n)
			}
		}
		return out
	}
	out := make([]string, len(matches))
	for i, m := range matches {
		out[i] = m.Str
	}
	return out
}
