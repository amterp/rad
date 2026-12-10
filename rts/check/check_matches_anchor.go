package check

import (
	"regexp"
	"strings"

	"github.com/amterp/rad/rts/rl"
)

// Check: a matches() pattern written as a search.
//
// matches() is a full-string match by default - the runtime wraps the pattern
// as ^(?:pattern)$ - so a leading '^' adds nothing. Someone who writes one
// without a closing '$' was almost always writing a prefix search and forgot
// partial=true, and the call quietly returns false: matches("# hi", r"^#\s").
//
// It's a hint, not a warning: `^\d+` used as "all digits" is redundant but
// correct, and a warning would nag on working code.
func (c *RadCheckerImpl) addMatchesPrefixAnchorHints(resolved *Resolved, d *[]Diagnostic) {
	if c.ast == nil || resolved == nil {
		return
	}

	ufcsCalls := collectUfcsCalls(c.ast)

	walkAST(c.ast, func(node rl.Node) {
		call, ok := node.(*rl.Call)
		if !ok {
			return
		}
		if name, ok := builtinCallName(call, resolved); !ok || name != "matches" {
			return
		}
		patternIdx := 1
		if ufcsCalls[call] {
			patternIdx--
		}
		if patternIdx >= len(call.Args) {
			return
		}
		pattern, ok := call.Args[patternIdx].(*rl.LitString)
		if !ok || !pattern.Simple {
			return
		}
		if !partialIsOffForSure(call) || !readsAsPrefixSearch(pattern.Value) {
			return
		}

		diag := NewDiagnosticHintFromSpan(pattern.Span(), c.src,
			"This pattern starts with '^', but matches() already matches the whole string",
			rl.ErrMatchesAnchoredPartial)
		suggestion := "Pass partial=true for a prefix match, or drop the '^'."
		diag.Suggestion = &suggestion
		*d = append(*d, diag)
	})
}

// partialIsOffForSure reports whether the call leaves partial at its false
// default, or passes a literal false. Anything computed could be true.
func partialIsOffForSure(call *rl.Call) bool {
	for _, arg := range call.NamedArgs {
		if arg.Name != "partial" {
			continue
		}
		b, ok := arg.Value.(*rl.LitBool)
		return ok && !b.Value
	}
	return true
}

var leadingFlagGroup = regexp.MustCompile(`^\(\?[a-zA-Z]+\)`)

// readsAsPrefixSearch reports whether a full-match pattern opens with '^' but
// leaves its end open, the shape of a search regex.
//
// It stays quiet whenever the pattern still does what it says under a full
// match: an end anchor ('$' or \z, possibly inside closing groups), a tail of
// .* or .+ that swallows the rest of the line, or (?m), under which '^' means
// "start of a line" and is no longer redundant.
func readsAsPrefixSearch(p string) bool {
	for {
		flags := leadingFlagGroup.FindString(p)
		if flags == "" {
			break
		}
		if strings.Contains(flags, "m") {
			return false
		}
		p = p[len(flags):]
	}
	if !strings.HasPrefix(p, "^") || len(p) == 1 {
		return false
	}

	end := p
	for strings.HasSuffix(end, ")") && !isEscapedAt(end, len(end)-1) {
		end = end[:len(end)-1]
	}
	if strings.HasSuffix(end, "$") && !isEscapedAt(end, len(end)-1) {
		return false
	}
	if strings.HasSuffix(end, `\z`) && !isEscapedAt(end, len(end)-2) {
		return false
	}

	tail := strings.TrimSuffix(end, "?")
	for _, open := range []string{".*", ".+"} {
		if strings.HasSuffix(tail, open) && !isEscapedAt(tail, len(tail)-2) {
			return false
		}
	}
	return true
}

// isEscapedAt reports whether the byte at i is preceded by an odd number of
// backslashes, making it a literal rather than a metacharacter.
func isEscapedAt(s string, i int) bool {
	n := 0
	for j := i - 1; j >= 0 && s[j] == '\\'; j-- {
		n++
	}
	return n%2 == 1
}
