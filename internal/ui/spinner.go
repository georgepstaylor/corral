package ui

import (
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// RunWithSpinner runs work in a goroutine while a bubbletea spinner animates
// in the foreground. Returns once work() completes. If the user hits ctrl-c
// the spinner exits but work() keeps running to completion (we can't safely
// cancel an in-flight network request without leaving auth state half-written).
func RunWithSpinner(label string, work func()) {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(ColorAccent)

	p := tea.NewProgram(spinnerModel{spinner: s, label: label, work: work})
	_, _ = p.Run()
}

type spinnerDoneMsg struct{}

type spinnerModel struct {
	spinner spinner.Model
	label   string
	work    func()
	done    bool
}

func (m spinnerModel) Init() tea.Cmd {
	work := m.work
	return tea.Batch(m.spinner.Tick, func() tea.Msg {
		work()
		return spinnerDoneMsg{}
	})
}

func (m spinnerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case spinnerDoneMsg:
		m.done = true
		return m, tea.Quit
	}
	var cmd tea.Cmd
	m.spinner, cmd = m.spinner.Update(msg)
	return m, cmd
}

func (m spinnerModel) View() string {
	if m.done {
		return ""
	}
	return "  " + m.spinner.View() + " " + StyleMuted.Render(m.label)
}
