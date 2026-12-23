/*
Copyright © 2026 54L1M
*/
package cmd

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

var listRows = [][]string{
	{"db", "Connect DB using env vars"},
	{"udm-report-served", "DAY-0 check after #2733 deploy + udm_report_context switch: report contexts served by the UDM route, per day (pair with udm-report-fallback, must stay empty)"},
	{"restore-dev-db", "Drop local Postgres db and restore it from a dump (custom, .sql or .sql.gz)"},
}

// assertFits checks that every rendered line fits in w columns and starts with
// a border, i.e. nothing was pushed outside the box.
func assertFits(t *testing.T, out string, w int) {
	t.Helper()
	for i, line := range strings.Split(out, "\n") {
		if lipgloss.Width(line) >= w {
			t.Errorf("termWidth %d: line too wide (%d): %q", w, lipgloss.Width(line), line)
		}
		if !strings.ContainsAny(string([]rune(line)[0]), "│┌├└") {
			t.Errorf("termWidth %d: line %d does not start with a border: %q", w, i, line)
		}
	}
}

func TestRenderListTableWrapsDescriptionOnly(t *testing.T) {
	for _, w := range []int{50, 80, 120} {
		out := renderListTable(listRows, w)
		assertFits(t, out, w)
		for _, row := range listRows {
			if !strings.Contains(out, row[0]) {
				t.Errorf("termWidth %d: name %q was wrapped or dropped", w, row[0])
			}
		}
	}
}

func TestRenderListTableVeryNarrow(t *testing.T) {
	// Too narrow to keep the name column intact: lipgloss shrinks both
	// columns, but the box must still fit.
	out := renderListTable(listRows, 30)
	assertFits(t, out, 30)
	if !strings.Contains(out, "DAY-0") {
		t.Errorf("description content missing from output")
	}
}

func TestRenderListTableNaturalWidth(t *testing.T) {
	rows := [][]string{{"db", "Connect DB using env vars"}}
	natural := renderListTable(rows, 0)
	// A terminal wider than the table must not stretch or wrap it.
	if got := renderListTable(rows, 200); got != natural {
		t.Errorf("table narrower than the terminal should be rendered at its natural width")
	}
	// Unknown width: never wrap.
	long := [][]string{{"x", strings.Repeat("y", 300)}}
	if got := lipgloss.Width(renderListTable(long, 0)); got < 300 {
		t.Errorf("width 0 should leave the table at its natural width, got %d columns", got)
	}
}

func TestWrapText(t *testing.T) {
	got := wrapText("one two three four", 9)
	if want := "one two\nthree\nfour"; got != want {
		t.Errorf("wrapText = %q, want %q", got, want)
	}
	// Words longer than the width are hard-broken rather than overflowing.
	for _, line := range strings.Split(wrapText(strings.Repeat("y", 25), 10), "\n") {
		if lipgloss.Width(line) > 10 {
			t.Errorf("line %q exceeds width 10", line)
		}
	}
}
