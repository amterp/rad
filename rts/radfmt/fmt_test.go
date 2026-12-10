package radfmt

import (
	"errors"
	"strings"
	"testing"
)

// Stability guarantee: already-canonical source must round-trip byte-for-byte
// unchanged (changed=false, ok=true), so formatting an idiomatic script is a
// no-op. The args-block case exercises a canonical (column-aligned) declaration
// block.
func TestFormat_SpineRoundTrips(t *testing.T) {
	cases := []string{
		"a = 1\n",
		"#!/usr/bin/env rad\nprint(\"hi\")\n",
		"args:\n    name str\n    age  int = 30  # An age.\n\nprint(name)\n",
		"// leading comment\nx = 1 // trailing\n",
		"a = { \"x\": 1, y: 2 }\nb = [1, 2, 3]\n",
	}
	for _, src := range cases {
		out, changed, ok := Format(src)
		if !ok {
			t.Errorf("ok=false for valid source:\n%q", src)
			continue
		}
		if out != src {
			t.Errorf("spine altered source:\n in: %q\nout: %q", src, out)
		}
		if changed {
			t.Errorf("changed=true but spine should be verbatim:\n%q", src)
		}
	}
}

// A file whose only problem is CRLF line endings must be reported as changed
// (and normalized to LF), not silently passed over - changed is compared against
// the original input, not the normalized form.
func TestFormat_CRLFOnlyIsChanged(t *testing.T) {
	out, changed, ok := Format("x = 1\r\ny = 2\r\n")
	if !ok {
		t.Fatal("ok=false for valid CRLF source")
	}
	if !changed {
		t.Error("CRLF-only difference should report changed=true")
	}
	if out != "x = 1\ny = 2\n" {
		t.Errorf("CRLF not normalized to LF: %q", out)
	}
}

// Safety: source with syntax errors must be returned unchanged with ok=false -
// the formatter never touches code it couldn't fully parse.
func TestFormat_InvalidSourceIsNoOp(t *testing.T) {
	bad := []string{
		"a = = 1\n",
		"if x\n", // missing colon / body
		"print(\n",
	}
	for _, src := range bad {
		out, changed, ok := Format(src)
		if ok {
			t.Errorf("expected ok=false for invalid source: %q", src)
		}
		if out != src || changed {
			t.Errorf("invalid source should be an unchanged no-op: in=%q out=%q changed=%v", src, out, changed)
		}
	}
}

// A parse failure must say where, so a user can go to the line instead of
// bisecting the file.
func TestFormatDetailed_ParseErrorHasLocation(t *testing.T) {
	cases := []struct{ src, want string }{
		{"x = 1\ny = = 2\n", "syntax error at 2:"},
		{"print(\n", "syntax error at "},
	}
	for _, tc := range cases {
		r := FormatDetailed(tc.src)
		var pe *ParseError
		if !errors.As(r.Err, &pe) {
			t.Errorf("%q: want a *ParseError, got %v", tc.src, r.Err)
			continue
		}
		if !strings.HasPrefix(r.Err.Error(), tc.want) {
			t.Errorf("%q: message %q should start with %q", tc.src, r.Err.Error(), tc.want)
		}
		if r.Out != tc.src || r.Changed {
			t.Errorf("%q: a failed format must hand back the source unchanged", tc.src)
		}
	}
}
