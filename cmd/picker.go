package cmd

import (
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
)

type profileItem struct {
	name   string
	active bool
	meta   ProfileMeta
}

func (p profileItem) Title() string {
	if p.active {
		return styleAccent.Render("● " + p.name)
	}
	return styleMuted.Render("○ ") + p.name
}

func (p profileItem) Description() string {
	parts := []string{}
	if p.active {
		parts = append(parts, styleMuted.Render("active"))
	}
	if p.meta.AccountID != "" {
		id := p.meta.AccountID
		if len(id) > 8 {
			id = id[:8] + "…"
		}
		parts = append(parts, styleMuted.Render("account: "+id))
	}
	if _, err := os.Stat(profilePath(p.name)); os.IsNotExist(err) {
		parts = append(parts, styleMuted.Render("no credentials — will login"))
	}
	return strings.Join(parts, "  ")
}

func (p profileItem) FilterValue() string { return p.name }

type pickerModel struct {
	list   list.Model
	chosen string
	quit   bool
}

func (m pickerModel) Init() tea.Cmd { return nil }

func (m pickerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			if i, ok := m.list.SelectedItem().(profileItem); ok {
				m.chosen = i.name
				return m, tea.Quit
			}
		case "q", "ctrl+c", "esc":
			m.quit = true
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		m.list.SetSize(msg.Width, msg.Height-5)
	}
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m pickerModel) View() string {
	footer := styleMuted.Render("/ filter · enter select · esc quit")
	return "\n" + lipgloss.JoinVertical(lipgloss.Left, m.list.View(), "", footer)
}

func runPicker(cfg Config) (chosen string, quit bool) {
	active := activeProfile(cfg)
	names := sortedNames(cfg)

	items := make([]list.Item, 0, len(names))
	startIndex := 0
	for idx, n := range names {
		isActive := n == active
		if isActive {
			startIndex = idx
		}
		items = append(items, profileItem{name: n, active: isActive, meta: cfg.Profiles[n]})
	}

	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.Foreground(colorAccent).BorderForeground(colorAccent)
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.Foreground(colorMuted).BorderForeground(colorAccent)

	l := list.New(items, delegate, 0, 0)
	l.Title = "Switch Cloudflare account"
	l.Styles.Title = lipgloss.NewStyle().Foreground(colorWhite).Background(colorAccent).Padding(0, 1).Bold(true)
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(true)
	l.Select(startIndex)

	p := tea.NewProgram(pickerModel{list: l}, tea.WithAltScreen())
	result, err := p.Run()
	if err != nil {
		fail("picker error: " + err.Error())
		os.Exit(1)
	}
	final := result.(pickerModel)
	return final.chosen, final.quit
}

func runHuhPicker(cfg Config) (chosen string, quit bool) {
	active := activeProfile(cfg)
	names := sortedNames(cfg)
	options := make([]huh.Option[string], len(names))
	for i, n := range names {
		title := n
		if n == active {
			title = n + " (active)"
		}
		options[i] = huh.NewOption(title, n)
	}
	var sel string
	if err := huh.NewForm(huh.NewGroup( //nolint
		huh.NewSelect[string]().
			Title("Switch Cloudflare profile").
			Description("Uses the same style as picking an account during `wr add`.").
			Options(options...).
			Value(&sel),
	)).Run(); err != nil {
		return "", true
	}
	return sel, false
}

func sortedNames(cfg Config) []string {
	names := make([]string, 0, len(cfg.Profiles))
	for n := range cfg.Profiles {
		names = append(names, n)
	}
	for i := 0; i < len(names); i++ {
		for j := i + 1; j < len(names); j++ {
			if names[i] > names[j] {
				names[i], names[j] = names[j], names[i]
			}
		}
	}
	return names
}
