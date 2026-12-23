/*
Copyright © 2026 54L1M
*/
package cmd

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"

	"github.com/54L1M/snip/internal/store"
	"github.com/54L1M/snip/internal/ui"
)

var lsCmd = &cobra.Command{
	Use:     "ls",
	Aliases: []string{"list"},
	Short:   "List saved snippets.",
	Long:    `Lists every saved snippet with its description.`,
	Args:    cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		st, err := store.Load()
		if err != nil {
			return err
		}
		if len(st.Snippets) == 0 {
			fmt.Println(ui.WarningStyle.Render("No snippets yet. Add one with `snip add <name> --cmd \"...\"`."))
			return nil
		}

		names := make([]string, 0, len(st.Snippets))
		for name := range st.Snippets {
			names = append(names, name)
		}
		sort.Strings(names)

		rows := make([][]string, 0, len(names))
		for _, name := range names {
			rows = append(rows, []string{name, st.Snippets[name].Description})
		}

		width := 0
		if w, _, err := term.GetSize(os.Stdout.Fd()); err == nil {
			width = w
		}
		fmt.Println(renderListTable(rows, width))
		return nil
	},
}

// renderListTable renders the NAME/DESCRIPTION table. When the table would be
// wider than a terminal termWidth columns wide, descriptions are wrapped inside
// their cell so the terminal doesn't wrap the row and break the border. The
// NAME column keeps its natural width (names are what the user types), unless
// the terminal is too narrow even for that, in which case lipgloss shrinks
// both columns. A termWidth of 0 (unknown, e.g. not a TTY) leaves the table at
// its natural width.
func renderListTable(rows [][]string, termWidth int) string {
	// Leave one spare column so a table filling the terminal exactly doesn't
	// trigger an extra wrap.
	maxWidth := termWidth - 1
	if termWidth > 0 && lipgloss.Width(buildListTable(rows).String()) > maxWidth {
		// Three vertical borders plus one column of padding either side of
		// each cell.
		const frame = 3 + 4
		nameWidth := lipgloss.Width("NAME")
		for _, row := range rows {
			nameWidth = max(nameWidth, lipgloss.Width(row[0]))
		}
		const minDescWidth = 20
		if descWidth := maxWidth - frame - nameWidth; descWidth >= minDescWidth {
			wrapped := make([][]string, len(rows))
			for i, row := range rows {
				wrapped[i] = []string{row[0], wrapText(row[1], descWidth)}
			}
			return buildListTable(wrapped).String()
		}
		return buildListTable(rows).Width(maxWidth).String()
	}
	return buildListTable(rows).String()
}

// wrapText word-wraps s to width columns, breaking words longer than width.
func wrapText(s string, width int) string {
	lines := strings.Split(lipgloss.NewStyle().Width(width).Render(s), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	return strings.Join(lines, "\n")
}

// buildListTable builds the styled NAME/DESCRIPTION table at its natural width.
func buildListTable(rows [][]string) *table.Table {
	return table.New().
		Border(lipgloss.NormalBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(ui.Gray)).
		Headers("NAME", "DESCRIPTION").
		StyleFunc(func(row, col int) lipgloss.Style {
			if row == table.HeaderRow {
				return ui.HeaderStyle.Padding(0, 1)
			}
			if row%2 == 0 {
				return ui.EvenRowStyle
			}
			return ui.OddRowStyle
		}).
		Rows(rows...)
}
