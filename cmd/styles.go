package cmd

import (
	"fmt"
	"os"

	"github.com/charmbracelet/lipgloss"
)

var (
	colorAccent = lipgloss.Color("#7C3AED")
	colorRed    = lipgloss.Color("#EF4444")
	colorGreen  = lipgloss.Color("#10B981")
	colorMuted  = lipgloss.Color("#6B7280")
	colorWhite  = lipgloss.Color("#F9FAFB")

	styleSuccess = lipgloss.NewStyle().Foreground(colorGreen).Bold(true)
	styleError   = lipgloss.NewStyle().Foreground(colorRed).Bold(true)
	styleMuted   = lipgloss.NewStyle().Foreground(colorMuted)
	styleAccent  = lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
	styleBold    = lipgloss.NewStyle().Bold(true)

	styleBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorAccent).
			Padding(0, 1)
)

func success(msg string) { fmt.Println(styleSuccess.Render("✓") + "  " + msg) }
func fail(msg string)    { fmt.Fprintln(os.Stderr, styleError.Render("✗")+"  "+msg) }
