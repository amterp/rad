package check

import (
	"strings"

	"github.com/amterp/rad/rts/rl"
)

// Check: a shell command whose whole body is one string interpolation.
//
// Since v0.12 an interpolated value is quoted as one argument, so
// $`{cmd}` with cmd = "echo hi" runs a program literally named "echo hi" and
// fails with exit 127. A command held in a string is run with $cmd instead.
//
// Only a variable typed str fires. A list interpolation expands to one
// argument per element, so $`{argv}` is the right way to run an argv list, and
// a dynamic value might be either. It's a warning rather than an error because
// a one-word command ($`{editor}` with editor = "vim") runs fine; $cmd is
// right either way, so the advice is always safe to take.
func (c *RadCheckerImpl) addShellWholeInterpolationWarnings(resolved *Resolved, info *TypeInfo, d *[]Diagnostic) {
	if c.ast == nil || resolved == nil || info == nil {
		return
	}

	walkAST(c.ast, func(node rl.Node) {
		lit, ok := shellCommandLiteral(node)
		if !ok || lit.Simple {
			return
		}
		seg, ok := soleInterpolation(lit)
		if !ok || !interpolatesStrVar(seg.Expr, resolved, info) {
			return
		}

		diag := NewDiagnosticWarnFromSpan(lit.Span(), c.src,
			"The whole command is one interpolation, so it runs as a single quoted word",
			rl.ErrShellCmdWholeInterpolation)
		name := safeSlice(c.src, seg.Expr.Span().StartByte, seg.Expr.Span().EndByte)
		suggestion := "Run a command held in a string as $" + name +
			". See https://amterp.dev/rad/migrations/v0.12/"
		diag.Suggestion = &suggestion
		*d = append(*d, diag)
	})
}

// interpolatesStrVar reports whether expr is a variable known to hold a str.
//
// The type checker doesn't descend into string interpolations, so there is no
// per-expression type to read; a variable's symbol type is the next best thing.
// That limits the check to plain variables, which is the shape this mistake
// takes: a command built up in a string, then run.
func interpolatesStrVar(expr rl.Node, resolved *Resolved, info *TypeInfo) bool {
	ident, ok := expr.(*rl.Identifier)
	if !ok {
		return false
	}
	sym, ok := resolved.Uses[ident]
	if !ok || sym == nil {
		return false
	}
	t, known := info.SymbolTypes[sym]
	return known && isStr(t)
}

// soleInterpolation returns the one interpolation in a command literal whose
// other segments are only whitespace.
func soleInterpolation(lit *rl.LitString) (rl.StringSegment, bool) {
	var found rl.StringSegment
	count := 0
	for _, seg := range lit.Segments {
		if seg.IsLiteral {
			if strings.TrimSpace(seg.Text) != "" {
				return rl.StringSegment{}, false
			}
			continue
		}
		found = seg
		count++
	}
	return found, count == 1
}
