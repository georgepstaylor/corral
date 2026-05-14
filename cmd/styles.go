package cmd

import (
	"fmt"
	"os"

	"github.com/charmbracelet/lipgloss"
)

// Cloudflare brand palette. Primary orange + sunrise yellow are official; the
// success/error/muted picks are tuned to read well next to the orange.
var (
	colorAccent  = lipgloss.Color("#F38020") // Cloudflare Orange
	colorAccent2 = lipgloss.Color("#FBAD41") // Sunrise Yellow (secondary)
	colorRed     = lipgloss.Color("#BD2031") // Cloudflare-leaning red
	colorGreen   = lipgloss.Color("#46A758") // success green that pairs with orange
	colorMuted   = lipgloss.Color("#71717A") // zinc-500
	colorWhite   = lipgloss.Color("#FFFFFF")

	styleSuccess = lipgloss.NewStyle().Foreground(colorGreen).Bold(true)
	styleError   = lipgloss.NewStyle().Foreground(colorRed).Bold(true)
	styleMuted   = lipgloss.NewStyle().Foreground(colorMuted)
	styleAccent  = lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
	styleAccent2 = lipgloss.NewStyle().Foreground(colorAccent2).Bold(true)
	styleBold    = lipgloss.NewStyle().Bold(true)

	styleBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorAccent).
			Padding(0, 1)
)

func success(msg string) { fmt.Println(styleSuccess.Render("✓") + "  " + msg) }
func fail(msg string)    { fmt.Fprintln(os.Stderr, styleError.Render("✗")+"  "+msg) }
