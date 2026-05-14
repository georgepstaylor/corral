package cmd

import (
	"fmt"
	"strings"
)

func cmdHelp() {
	header := styleAccent.Render("wr") + "  " + styleMuted.Render("wrangler account switcher")

	commands := [][]string{
		{"wr", "interactive profile picker (type to fuzzy-filter)"},
		{"wr use", "same as wr"},
		{"wr use <query>", "fuzzy match; auto-switch on a unique hit"},
		{"wr add", "add a new profile via wrangler login"},
		{"wr ls", "list all profiles"},
		{"wr rm <name>", "remove a profile"},
		{"wr which", "show the active profile"},
		{"wr help", "show this help"},
	}

	colWidth := 0
	for _, row := range commands {
		if len(row[0]) > colWidth {
			colWidth = len(row[0])
		}
	}

	var sb strings.Builder
	for _, row := range commands {
		pad := strings.Repeat(" ", colWidth-len(row[0]))
		sb.WriteString("  " + styleAccent.Render(row[0]) + pad + "  " + styleMuted.Render(row[1]) + "\n")
	}

	fmt.Println("\n" + header + "\n\n" + sb.String())
}
