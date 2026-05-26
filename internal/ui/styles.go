package ui

import (
	"fmt"
	"os"

	"github.com/charmbracelet/lipgloss"
)

// Cloudflare brand palette. Primary orange + sunrise yellow are official; the
// success/error/muted picks are tuned to read well next to the orange.
var (
	ColorAccent  = lipgloss.Color("#F38020") // Cloudflare Orange
	ColorAccent2 = lipgloss.Color("#FBAD41") // Sunrise Yellow (secondary)
	colorRed     = lipgloss.Color("#BD2031") // Cloudflare-leaning red
	colorGreen   = lipgloss.Color("#46A758") // success green that pairs with orange
	colorMuted   = lipgloss.Color("#71717A") // zinc-500
	ColorWhite   = lipgloss.Color("#FFFFFF")

	StyleSuccess = lipgloss.NewStyle().Foreground(colorGreen).Bold(true)
	StyleError   = lipgloss.NewStyle().Foreground(colorRed).Bold(true)
	StyleMuted   = lipgloss.NewStyle().Foreground(colorMuted)
	StyleAccent  = lipgloss.NewStyle().Foreground(ColorAccent).Bold(true)
	StyleAccent2 = lipgloss.NewStyle().Foreground(ColorAccent2).Bold(true)
	StyleBold    = lipgloss.NewStyle().Bold(true)

	StyleBox = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorAccent).
			Padding(0, 1)
)

func Success(msg string) { fmt.Println(StyleSuccess.Render("✓") + "  " + msg) }
func Fail(msg string)    { fmt.Fprintln(os.Stderr, StyleError.Render("✗")+"  "+msg) }
