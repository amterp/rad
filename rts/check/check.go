package check

import (
	"errors"
	"strconv"
	"unicode"

	"github.com/amterp/rad/rts"
	"github.com/amterp/rad/rts/rl"
	ts "github.com/tree-sitter/go-tree-sitter"
)

type RadChecker interface {
	UpdateSrc(src string)
	Update(tree *rts.RadTree, src string, ast *rl.SourceFile)
	SetStrict(strict bool)
	Check() (Result, error)
}

type RadCheckerImpl struct {
	parser *rts.RadParser
	tree   *rts.RadTree
	src    string
	ast    *rl.SourceFile
	// strict opts into advisory diagnostics that are suppressed by default
	// (see strictOnlyCodes). Off unless the caller flips it on.
	strict bool
}

func NewChecker() (RadChecker, error) {
	parser, err := rts.NewRadParser()
	if err != nil {
		return nil, err
	}
	tree := parser.Parse("")
	return NewCheckerWithTree(tree, parser, "", nil), nil
}

func NewCheckerWithTree(tree *rts.RadTree, parser *rts.RadParser, src string, ast *rl.SourceFile) RadChecker {
	return &RadCheckerImpl{
		parser: parser,
		tree:   tree,
		src:    src,
		ast:    ast,
	}
}

func (c *RadCheckerImpl) UpdateSrc(src string) {
	if c.tree == nil {
		c.tree = c.parser.Parse(src)
	} else {
		c.tree.Update(c.parser, src)
	}
	c.src = src
	// Attempt AST conversion for AST-based checks.
	// Falls back to nil on invalid syntax (converter may panic on ERROR nodes).
	c.ast = c.tryConvertAST(src)
}

func (c *RadCheckerImpl) tryConvertAST(src string) (ast *rl.SourceFile) {
	defer func() {
		if r := recover(); r != nil {
			ast = nil
		}
	}()
	return rts.ConvertCST(c.tree.Root(), src, "<check>")
}

func (c *RadCheckerImpl) Update(tree *rts.RadTree, src string, ast *rl.SourceFile) {
	c.tree = tree
	c.src = src
	c.ast = ast
}

func (c *RadCheckerImpl) SetStrict(strict bool) {
	c.strict = strict
}

func (c *RadCheckerImpl) Check() (Result, error) {
	diagnostics := make([]Diagnostic, 0)
	c.addInvalidNodes(&diagnostics)
	c.addIntLiteralOutOfRangeErrors(&diagnostics)
	c.addFormatSpecWhitespaceErrors(&diagnostics)
	c.addIntScientificNotationErrors(&diagnostics)
	c.addFnParamScientificNotationErrors(&diagnostics)

	// Resolve once and share across checks that need the symbol table.
	// Subsequent commits will rebuild more checks on this view.
	var resolved *Resolved
	var typeInfo *TypeInfo
	if c.ast != nil {
		resolved = Resolve(c.ast)
		typeInfo = TypeCheck(c.ast, resolved)
	}

	c.addUnknownFunctionHints(resolved, &diagnostics)
	c.addBindIssues(resolved, &diagnostics)
	c.addTypeIssues(typeInfo, &diagnostics)
	c.addBreakContinueOutsideLoopErrorsAST(&diagnostics)
	c.addReturnOutsideFunctionErrorsAST(&diagnostics)
	c.addInvalidAssignmentLHSErrorsAST(&diagnostics)
	c.addDeprecatedBlockKeywordErrors(&diagnostics)
	c.addRadOptionNoEffectWarnings(&diagnostics)
	c.addShellInterpolationQuoteErrors(&diagnostics)
	c.addShellWholeInterpolationWarnings(resolved, typeInfo, &diagnostics)
	c.addCommandBlockErrors(&diagnostics)
	c.addArgConstraintErrors(&diagnostics)
	c.addRelationalConstraintNameErrors(&diagnostics)
	c.addRegexPatternWithoutRegexArgWarnings(resolved, &diagnostics)
	c.addMatchesPrefixAnchorHints(resolved, &diagnostics)
	c.addConstantInterpolationWarnings(&diagnostics)
	c.addMisleadingShellCaptureNameWarnings(&diagnostics)
	c.addShellExprAccessorErrors(&diagnostics)
	return Result{
		Diagnostics: diagnostics,
		Resolved:    resolved,
		Types:       typeInfo,
	}, nil
}

// addUnknownFunctionHints is retained as a no-op shim. The binder
// now emits a hard RAD20028 (Undefined identifier) for every
// unresolved name including call-site fn names, with a did-you-
// mean suggestion. The old RAD40003 hint was a strictly weaker
// version of the same signal; keeping both around would double-
// surface the problem.
func (c *RadCheckerImpl) addUnknownFunctionHints(resolved *Resolved, d *[]Diagnostic) {
}

// addTypeIssues surfaces type-checker findings (type mismatches, arg
// count errors, etc.) as Diagnostics. Empty in Phase 2a since the
// type checker hasn't started emitting yet; wiring it up now means
// later sub-commits don't need to touch the orchestration code.
func (c *RadCheckerImpl) addTypeIssues(info *TypeInfo, d *[]Diagnostic) {
	if info == nil {
		return
	}
	for _, issue := range info.Issues {
		if strictOnlyCodes[issue.Code] {
			// Suppressed by default; surfaced only under --strict, and then
			// as a warning rather than its emit-time severity.
			if !c.strict {
				continue
			}
			issue.Severity = IssueWarning
		}
		*d = append(*d, diagnosticFromBindIssue(issue, c.src))
	}
}

// strictOnlyCodes are advisory diagnostics that `rad check` hides by default
// and surfaces only under --strict. RAD30011 (unhandled fallible call) is the
// first: the concept is valuable (the parse_int-on-bad-input footgun is real),
// but it fires on every fallible builtin - now(), round(), clamp(), zip(),
// confirm(), ... - so on by default it drowns the signal (it was ~73% of all
// hints in a real-script sweep). Strict mode is the opt-in for users who want
// the nudge. Keep this table small; it's the single place a code opts in.
var strictOnlyCodes = map[rl.Error]bool{
	rl.ErrUnhandledFallibleCall: true,
}

// addBindIssues surfaces structural findings the binder collected
// (duplicate params, fn/arg shadowing) as Diagnostics. Each issue
// carries its own severity so the binder, not the checker, decides
// how loudly to flag a problem.
func (c *RadCheckerImpl) addBindIssues(resolved *Resolved, d *[]Diagnostic) {
	if resolved == nil {
		return
	}
	for _, issue := range resolved.Issues {
		*d = append(*d, diagnosticFromBindIssue(issue, c.src))
	}
}

// diagnosticFromBindIssue is the single conversion point from the
// binder/type-checker's BindIssue value-type into a Diagnostic that
// the checker layer can hand to the renderer. Centralized so the
// Suggestion plumbing only lives in one place.
func diagnosticFromBindIssue(issue BindIssue, src string) Diagnostic {
	diag := NewDiagnosticFromSpan(issue.Span, src, issueSeverityToCheck(issue.Severity), issue.Message, codePtr(issue.Code))
	if issue.Suggestion != "" {
		s := issue.Suggestion
		diag.Suggestion = &s
	}
	return diag
}

// issueSeverityToCheck maps the binder's local IssueSeverity onto the
// checker's wider Severity scale. Kept in check.go (not resolve.go) so
// the binder doesn't drag the wider Severity enum into its imports.
func issueSeverityToCheck(s IssueSeverity) Severity {
	switch s {
	case IssueWarning:
		return Warning
	case IssueHint:
		return Hint
	default:
		return Error
	}
}

func codePtr(c rl.Error) *rl.Error { return &c }

func (c *RadCheckerImpl) addInvalidNodes(d *[]Diagnostic) {
	nodes := c.tree.FindInvalidNodes()
	var candidates []syntaxErrorCandidate
	for _, node := range nodes {
		msg, code, suggestion := GenerateErrorMessage(node, c.src)
		candidates = append(candidates, syntaxErrorCandidate{node, msg, code, suggestion})
	}
	for _, cand := range collapseNestedSyntaxErrors(candidates) {
		*d = append(*d, NewDiagnosticErrorWithSuggestion(cand.node, c.src, cand.msg, cand.code, cand.suggestion))
	}
}

type syntaxErrorCandidate struct {
	node       *ts.Node
	msg        string
	code       rl.Error
	suggestion *string
}

// isGeneric reports whether the candidate is the catch-all "Invalid syntax"
// that GenerateErrorMessage falls back to when it recognizes nothing.
func (s syntaxErrorCandidate) isGeneric() bool {
	return s.code == rl.ErrInvalidSyntax && s.msg == "Invalid syntax" && s.suggestion == nil
}

// collapseNestedSyntaxErrors keeps one diagnostic per typo. Tree-sitter often
// nests further invalid nodes inside the ERROR it opened for a single mistake -
// `bad syntax here!!!` gives an ERROR over the whole line with another around
// `!!!` - and each would otherwise report. Within one nest, the outermost
// specific diagnostic wins and everything inside it is dropped. When the
// outermost is only the generic "Invalid syntax", it gives way to the specific
// diagnostics nested in it, which say more about the same text. Invalid nodes
// in separate subtrees share no ERROR ancestor and each still report.
func collapseNestedSyntaxErrors(candidates []syntaxErrorCandidate) []syntaxErrorCandidate {
	byID := make(map[uintptr]syntaxErrorCandidate, len(candidates))
	for _, cand := range candidates {
		byID[cand.node.Id()] = cand
	}
	// inside reports whether node has an invalid ancestor matching pred.
	inside := func(node *ts.Node, pred func(syntaxErrorCandidate) bool) bool {
		for p := node.Parent(); p != nil; p = p.Parent() {
			if anc, ok := byID[p.Id()]; ok && pred(anc) {
				return true
			}
		}
		return false
	}
	anything := func(syntaxErrorCandidate) bool { return true }
	specific := func(s syntaxErrorCandidate) bool { return !s.isGeneric() }

	hasSpecificDescendant := make(map[uintptr]bool)
	for _, cand := range candidates {
		if cand.isGeneric() {
			continue
		}
		for p := cand.node.Parent(); p != nil; p = p.Parent() {
			hasSpecificDescendant[p.Id()] = true
		}
	}

	var kept []syntaxErrorCandidate
	for _, cand := range candidates {
		if inside(cand.node, specific) {
			continue
		}
		if cand.isGeneric() && (inside(cand.node, anything) || hasSpecificDescendant[cand.node.Id()]) {
			continue
		}
		kept = append(kept, cand)
	}
	return kept
}

func nodeSrc(n *ts.Node, src string) string {
	start := int(n.StartByte())
	end := int(n.EndByte())
	if start < 0 || end > len(src) || start > end {
		return ""
	}
	return src[start:end]
}

// addIntLiteralOutOfRangeErrors flags integer literals whose value doesn't fit in
// a signed 64-bit int. Left unchecked, these reach rts.convertInt, which panics -
// and on the interpret path that conversion runs outside any recovery. We catch
// them here at the CST level (so it works even when the failed conversion left
// c.ast nil) and surface a clean diagnostic, which validateSyntax turns into a
// normal error exit before the panicking conversion is ever reached.
func (c *RadCheckerImpl) addIntLiteralOutOfRangeErrors(d *[]Diagnostic) {
	for _, node := range c.tree.FindNodes(rl.K_INT) {
		_, err := rts.ParseInt(nodeSrc(node, c.src))
		if err == nil || !errors.Is(err, strconv.ErrRange) {
			continue
		}
		suggestion := "ints are signed 64-bit (max 9223372036854775807) - use a float for " +
			"larger magnitudes, or write the minimum as `-9223372036854775807 - 1`."
		*d = append(*d, NewDiagnosticErrorWithSuggestion(
			node, c.src, "Integer literal is out of range", rl.ErrIntLiteralOutOfRange, &suggestion))
	}
}

// addFormatSpecWhitespaceErrors flags whitespace right after the ':' of an
// interpolation format spec. The grammar lexes that whitespace into the next
// token, so '{"id": 2}' carries a padding of " 2" - which rts.convertInt
// cannot parse and panics on, outside any recovery on the interpret path - and
// '{x: <3}' carries an alignment of " <", which silently right-aligns. Like
// addIntLiteralOutOfRangeErrors, this runs on the CST so it fires even when the
// failed conversion left c.ast nil. Whitespace elsewhere in a spec ('{x:>  3}')
// is skipped by the grammar and works, so only a child token that starts with
// whitespace is flagged.
func (c *RadCheckerImpl) addFormatSpecWhitespaceErrors(d *[]Diagnostic) {
	for _, spec := range c.tree.FindNodes(rl.K_FORMAT_SPECIFIER) {
		for _, child := range spec.Children(spec.Walk()) {
			text := nodeSrc(&child, c.src)
			if text == "" || !unicode.IsSpace(rune(text[0])) {
				continue
			}
			suggestion := "Remove the space after ':', or escape the '{' as '\\{' if it's meant literally."
			*d = append(*d, NewDiagnosticErrorWithSuggestion(
				&child, c.src, "Unexpected whitespace in format specifier", rl.ErrInvalidSyntax, &suggestion))
			break
		}
	}
}

func (c *RadCheckerImpl) addIntScientificNotationErrors(d *[]Diagnostic) {
	if c.ast == nil || c.ast.Args == nil {
		return
	}
	for _, decl := range c.ast.Args.Decls {
		if decl.TypeName != rl.T_INT || decl.Default == nil {
			continue
		}
		c.checkExprForNonWholeFloat(decl.Default, d)
	}
}

func (c *RadCheckerImpl) addFnParamScientificNotationErrors(d *[]Diagnostic) {
	if c.ast == nil {
		return
	}
	walkAST(c.ast, func(node rl.Node) {
		var params []rl.TypingFnParam
		switch n := node.(type) {
		case *rl.FnDef:
			if n.Typing != nil {
				params = n.Typing.Params
			}
		case *rl.Lambda:
			if n.Typing != nil {
				params = n.Typing.Params
			}
		default:
			return
		}
		for _, param := range params {
			if !isIntType(param.Type) {
				continue
			}
			if param.DefaultAST == nil || param.DefaultAST.Node == nil {
				continue
			}
			c.checkExprForNonWholeFloat(param.DefaultAST.Node, d)
		}
	})
}

// checkExprForNonWholeFloat walks an AST expression for LitFloat nodes whose
// values aren't whole numbers. This catches scientific notation like 1.5e2 used
// in int-typed defaults - the converter turns whole-number scientific notation
// into LitInt, so any remaining LitFloat IS the error case.
func (c *RadCheckerImpl) checkExprForNonWholeFloat(node rl.Node, d *[]Diagnostic) {
	walkAST(node, func(n rl.Node) {
		litFloat, ok := n.(*rl.LitFloat)
		if !ok {
			return
		}
		if litFloat.Value != float64(int64(litFloat.Value)) {
			msg := "Scientific notation value does not evaluate to a whole number"
			*d = append(*d, NewDiagnosticErrorFromSpan(litFloat.Span(), c.src, msg, rl.ErrScientificNotationNotWholeNumber))
		}
	})
}

// isIntType reports whether a typing is the simple int type.
// Returns false for union types, optional types, etc.
func isIntType(t *rl.TypingT) bool {
	if t == nil {
		return false
	}
	_, ok := (*t).(*rl.TypingIntT)
	return ok
}

// truncate shortens a string to maxLen, adding "..." if truncated.
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
