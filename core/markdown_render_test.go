package core

import (
	"strings"
	"testing"
)

func renderPlain(md string) string {
	return RenderMarkdownForTerminal(md).Plain()
}

func TestRenderInlineCodeSpans(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"single backticks", "run `rad check` first", "run rad check first"},
		{"double backticks hold a backtick", "use ``a`b`` here", "use a`b here"},
		{"padding stripped so a span can start with a backtick", "write `` $`ls` `` to run", "write $`ls` to run"},
		{"all-space content keeps its spaces", "a ``  `` b", "a    b"},
		{"unmatched opener is literal", "a ``b` c", "a ``b` c"},
		{"closer must match the opener's length", "``a```b``", "a```b"},
		{"two spans on one line", "`x` and ``y``", "x and y"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := renderPlain(tt.in); got != tt.want {
				t.Errorf("render(%q)\n got  %q\n want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestSplitMarkdownTableRowMultiBacktick(t *testing.T) {
	got := splitMarkdownTableRow("| ``$`a | b` `` | `c` | d |")
	want := []string{"``$`a | b` ``", "`c`", "d"}
	if strings.Join(got, "\x00") != strings.Join(want, "\x00") {
		t.Errorf("got %q, want %q", got, want)
	}
}

// RAD20046's table puts a shell-confirm form in a double-backtick span;
// the rendered doc must show the command, not leftover escapes.
func TestRenderErrorDoc20046Table(t *testing.T) {
	doc := GetErrorDoc("20046")
	if doc == "" {
		t.Fatal("no embedded doc for 20046")
	}
	out := renderPlain(doc)
	if !strings.Contains(out, "confirm $`...`") {
		t.Errorf("rendered RAD20046 doc lacks the confirm $`...` form:\n%s", out)
	}
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "confirm $") && strings.Contains(line, "\\`") {
			t.Errorf("escaped backtick leaked into rendered line: %q", line)
		}
	}
}
