package rts

import (
	"reflect"
	"testing"
)

func TestParseParamsSection(t *testing.T) {
	tests := []struct {
		name  string
		lines []string
		want  []FuncDocParam
	}{
		{
			name: "wrapped description joins continuation lines",
			lines: []string{
				"- `_items` (variadic `any`): values to print. Each is converted to",
				"  its string form via the default formatter.",
			},
			want: []FuncDocParam{{
				Name:        "_items",
				Type:        "variadic `any`",
				Description: "values to print. Each is converted to its string form via the default formatter.",
			}},
		},
		{
			name: "paren inside a code span does not end the type",
			lines: []string{
				"- `end` (`str`, keyword-only, default `\")\"`): trailing text.",
			},
			want: []FuncDocParam{{
				Name:        "end",
				Type:        "`str`, keyword-only, default `\")\"`",
				Description: "trailing text.",
			}},
		},
		{
			name:  "double-backtick span in type",
			lines: []string{"- `cmd` (`` `str` ``): a command."},
			want:  []FuncDocParam{{Name: "cmd", Type: "`` `str` ``", Description: "a command."}},
		},
		{
			name:  "bullet without a type",
			lines: []string{"- `x`: the value."},
			want:  []FuncDocParam{{Name: "x", Description: "the value."}},
		},
		{
			name: "continuation stops at the next bullet and at a blank line",
			lines: []string{
				"- `a` (`int`): first",
				"  line.",
				"- `b` (`int`): second.",
				"",
				"  Indented prose after a blank line is not part of b.",
			},
			want: []FuncDocParam{
				{Name: "a", Type: "`int`", Description: "first line."},
				{Name: "b", Type: "`int`", Description: "second."},
			},
		},
		{
			name: "unindented prose ends a bullet",
			lines: []string{
				"- `a` (`int`): first.",
				"Some prose.",
			},
			want: []FuncDocParam{{Name: "a", Type: "`int`", Description: "first."}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseParamsSection(tt.lines)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got  %#v\nwant %#v", got, tt.want)
			}
		})
	}
}
