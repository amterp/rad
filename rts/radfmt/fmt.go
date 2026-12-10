package radfmt

import (
	"errors"
	"fmt"
	"strings"

	"github.com/amterp/rad/rts"
	ts "github.com/tree-sitter/go-tree-sitter"
)

// normalizeLineEndings converts CRLF and bare CR to LF so formatting is
// line-ending agnostic and output is canonical. (radfmt is below core in the
// import graph, so it can't reuse core's helper - and this handles bare CR,
// which core's CRLF-only version does not.)
// [F2] normalize line endings to LF
func normalizeLineEndings(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

// Result is the outcome of FormatDetailed. On failure Out is the original
// source, Changed is false and Err says why.
type Result struct {
	Out     string
	Changed bool
	Err     error
}

// ParseError reports the first syntax error that stopped formatting, so a user
// can go straight to it instead of bisecting the file.
type ParseError struct {
	Line, Col int    // 1-based
	Near      string // source excerpt; empty when the parser expected a missing token
	Missing   string // the token the parser expected, for a missing-token error
}

func (e *ParseError) Error() string {
	if e.Missing != "" {
		return fmt.Sprintf("syntax error at %d:%d: missing '%s'", e.Line, e.Col, e.Missing)
	}
	return fmt.Sprintf("syntax error at %d:%d near '%s'", e.Line, e.Col, e.Near)
}

// ErrUnsafe means the source parsed but the formatter could not reproduce it
// faithfully. That is a formatter bug, not a problem with the script, and the
// message says so: reporting it as a parse error sends users hunting for a
// syntax mistake that isn't there.
var ErrUnsafe = errors.New("rad fmt could not reformat this file without changing it; " +
	"this is a rad fmt bug, please report it")

// Format canonically re-formats a Rad script. It is FormatDetailed without the
// reason for a failure.
func Format(src string) (out string, changed bool, ok bool) {
	r := FormatDetailed(src)
	return r.Out, r.Changed, r.Err == nil
}

// FormatDetailed canonically re-formats a Rad script.
//
// Formatting is deliberately conservative about failure: if the source has
// syntax errors, or the formatter panics on some construct, the result carries
// the original source unchanged and an Err. This guarantees `rad fmt` can never
// emit corrupted output - the worst case is a no-op.
func FormatDetailed(src string) (res Result) {
	// Compare against the original input (not the normalized form) so a
	// line-ending-only fix (CRLF -> LF) still reports changed=true and is
	// actually written. On any failure we return this original untouched.
	original := src
	failed := func(err error) Result { return Result{Out: original, Err: err} }

	// Any panic in the format pass degrades to a safe no-op rather than
	// producing (or persisting) corrupted output.
	defer func() {
		if r := recover(); r != nil {
			res = failed(ErrUnsafe)
		}
	}()

	src = normalizeLineEndings(src)

	formatted, wantSig, wantComments, err := formatRaw(src)
	if err != nil {
		return failed(err)
	}

	// Last line of defense: never emit output that parses to a different code
	// structure, or that dropped/duplicated a comment. If the formatter got it
	// wrong, degrade to a safe no-op rather than corrupting the user's script.
	if !structurallyEquivalent(formatted, wantSig, wantComments) {
		return failed(ErrUnsafe)
	}

	return Result{Out: formatted, Changed: formatted != original}
}

// formatRaw parses src and renders the formatted output WITHOUT the
// structural-equivalence guard. It returns the formatted text plus the input's
// structural signature and comment count so the caller (FormatDetailed) can
// verify equivalence. err is a *ParseError when src has parse errors. Tests use
// formatRaw to inspect raw formatter output (and assert structure preservation
// with a readable diff) rather than getting a silent no-op from the guard.
func formatRaw(src string) (out string, wantSig string, wantComments int, err error) {
	parser, err := rts.NewRadParser()
	if err != nil {
		return src, "", 0, err
	}
	defer parser.Close()

	tree := parser.Parse(src)
	if invalid := tree.FindInvalidNodes(); len(invalid) > 0 {
		return src, "", 0, newParseError(invalid[0], src)
	}

	root := tree.Root()
	if root == nil {
		return src, "", 0, ErrUnsafe
	}

	wantSig, wantComments = structuralSig(root)

	p := &printer{src: src}
	out = PrintDocToString(p.format(root), MaxWidth)
	return out, wantSig, wantComments, nil
}

// nearExcerptMaxRunes keeps the excerpt to one glance: enough to find the spot,
// not so much that a stray unclosed string dumps the rest of the file.
const nearExcerptMaxRunes = 20

func newParseError(n *ts.Node, src string) *ParseError {
	pos := n.StartPosition()
	e := &ParseError{Line: int(pos.Row) + 1, Col: int(pos.Column) + 1}
	if n.IsMissing() {
		e.Missing = n.Kind()
		return e
	}
	near := src[n.StartByte():n.EndByte()]
	if i := strings.IndexByte(near, '\n'); i >= 0 {
		near = near[:i]
	}
	if r := []rune(near); len(r) > nearExcerptMaxRunes {
		near = string(r[:nearExcerptMaxRunes]) + "..."
	}
	e.Near = near
	return e
}
