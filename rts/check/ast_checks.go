package check

import (
	"sort"
	"strings"

	"github.com/amterp/rad/rts/rl"
)

// --- AST-based checks ---
// These checks walk the Go-native AST and skip when ast is nil (invalid syntax).

// walkAST is a thin alias for rl.Walk. Kept as a package-local
// name so existing check-package callers read naturally. The
// shared walker lives in rl so the LSP analysis layer gets the
// same traversal semantics.
func walkAST(node rl.Node, visit func(rl.Node)) {
	rl.Walk(node, visit)
}

// walkASTChildren calls visit for each direct child of node.
func walkASTChildren(node rl.Node, visit func(rl.Node)) {
	for _, child := range node.Children() {
		visit(child)
	}
}

// Check 7: Break/continue outside loop (AST version)
func (c *RadCheckerImpl) addBreakContinueOutsideLoopErrorsAST(d *[]Diagnostic) {
	if c.ast == nil {
		return
	}
	c.walkASTForBreakContinue(c.ast, d, 0)
}

func (c *RadCheckerImpl) walkASTForBreakContinue(node rl.Node, d *[]Diagnostic, loopDepth int) {
	if node == nil {
		return
	}

	switch n := node.(type) {
	case *rl.Break:
		if loopDepth == 0 {
			msg := "'break' can only be used inside a loop"
			*d = append(*d, NewDiagnosticErrorFromSpan(n.Span(), c.src, msg, rl.ErrBreakOutsideLoop))
		}
		return
	case *rl.Continue:
		if loopDepth == 0 {
			msg := "'continue' can only be used inside a loop"
			*d = append(*d, NewDiagnosticErrorFromSpan(n.Span(), c.src, msg, rl.ErrContinueOutsideLoop))
		}
		return
	case *rl.ForLoop:
		loopDepth++
	case *rl.WhileLoop:
		loopDepth++
	case *rl.FnDef, *rl.Lambda:
		// break/continue don't cross function boundaries
		loopDepth = 0
	}

	walkASTChildren(node, func(child rl.Node) {
		c.walkASTForBreakContinue(child, d, loopDepth)
	})
}

// Check 8: Return/yield outside function (AST version)
func (c *RadCheckerImpl) addReturnOutsideFunctionErrorsAST(d *[]Diagnostic) {
	if c.ast == nil {
		return
	}
	c.walkASTForReturn(c.ast, d, false, false)
}

func (c *RadCheckerImpl) walkASTForReturn(node rl.Node, d *[]Diagnostic, inFunction, inYieldContext bool) {
	if node == nil {
		return
	}

	switch n := node.(type) {
	case *rl.Return:
		if !inFunction {
			msg := "'return' can only be used inside a function"
			*d = append(*d, NewDiagnosticErrorFromSpan(n.Span(), c.src, msg, rl.ErrReturnOutsideFunction))
		}
		return
	case *rl.Yield:
		if !inFunction && !inYieldContext {
			msg := "'yield' can only be used inside a function or switch expression"
			*d = append(*d, NewDiagnosticErrorFromSpan(n.Span(), c.src, msg, rl.ErrYieldOutsideFunction))
		}
		return
	case *rl.FnDef:
		inFunction = true
	case *rl.Lambda:
		inFunction = true
	case *rl.Switch:
		inYieldContext = true
	case *rl.Assign:
		// Assign.Children() flattens the catch block's stmts in
		// alongside the value-side children, which loses the
		// "inside a catch body" signal. Handle Assign explicitly so
		// the catch stmts get inYieldContext = true and the
		// canonical `x = foo() catch: yield 0` shape doesn't fire
		// RAD40005 spuriously.
		c.walkAssignForReturn(n, d, inFunction, inYieldContext)
		return
	case *rl.ExprStmt:
		// Same as Assign: ExprStmt also carries a CatchBlock that
		// gets flattened in Children().
		c.walkExprStmtForReturn(n, d, inFunction, inYieldContext)
		return
	case *rl.Shell:
		// Same as Assign: Shell also carries a CatchBlock.
		c.walkShellForReturn(n, d, inFunction, inYieldContext)
		return
	}

	walkASTChildren(node, func(child rl.Node) {
		c.walkASTForReturn(child, d, inFunction, inYieldContext)
	})
}

func (c *RadCheckerImpl) walkAssignForReturn(a *rl.Assign, d *[]Diagnostic, inFunction, inYieldContext bool) {
	for _, target := range a.Targets {
		c.walkASTForReturn(target, d, inFunction, inYieldContext)
	}
	for _, value := range a.Values {
		c.walkASTForReturn(value, d, inFunction, inYieldContext)
	}
	if a.Catch != nil {
		for _, stmt := range a.Catch.Stmts {
			c.walkASTForReturn(stmt, d, inFunction, true)
		}
	}
}

func (c *RadCheckerImpl) walkExprStmtForReturn(e *rl.ExprStmt, d *[]Diagnostic, inFunction, inYieldContext bool) {
	c.walkASTForReturn(e.Expr, d, inFunction, inYieldContext)
	if e.Catch != nil {
		for _, stmt := range e.Catch.Stmts {
			c.walkASTForReturn(stmt, d, inFunction, true)
		}
	}
}

func (c *RadCheckerImpl) walkShellForReturn(s *rl.Shell, d *[]Diagnostic, inFunction, inYieldContext bool) {
	for _, target := range s.Targets {
		c.walkASTForReturn(target, d, inFunction, inYieldContext)
	}
	c.walkASTForReturn(s.Cmd, d, inFunction, inYieldContext)
	if s.Catch != nil {
		for _, stmt := range s.Catch.Stmts {
			c.walkASTForReturn(stmt, d, inFunction, true)
		}
	}
}

// Check 9: Invalid assignment LHS (AST version)
func (c *RadCheckerImpl) addInvalidAssignmentLHSErrorsAST(d *[]Diagnostic) {
	if c.ast == nil {
		return
	}

	walkAST(c.ast, func(node rl.Node) {
		assign, ok := node.(*rl.Assign)
		if !ok {
			return
		}
		for _, target := range assign.Targets {
			c.validateAssignmentTargetAST(target, d)
		}
	})
}

// Check 10: Deprecated block keywords ('request', 'display')
func (c *RadCheckerImpl) addDeprecatedBlockKeywordErrors(d *[]Diagnostic) {
	if c.ast == nil {
		return
	}

	walkAST(c.ast, func(node rl.Node) {
		radBlock, ok := node.(*rl.RadBlock)
		if !ok {
			return
		}
		if radBlock.Keyword == rl.KEYWORD_REQUEST || radBlock.Keyword == rl.KEYWORD_DISPLAY {
			msg := "'" + radBlock.Keyword + "' blocks have been removed"
			suggestion := "Use a 'rad' block instead. See https://amterp.dev/rad/migrations/v0.9/"
			diag := NewDiagnosticErrorFromSpan(radBlock.KeywordSpan, c.src, msg, rl.ErrDeprecatedBlockKeyword)
			diag.Suggestion = &suggestion
			*d = append(*d, diag)
		}
	})
}

// Check 12: Hand-written quotes around an interpolation in a shell command.
//
// Rad quotes interpolated values itself, so quotes the script adds around one
// are no longer doing the job they were added for - they now land in the
// argument as literal characters. This fires on the pre-quoting idiom so a
// migrating script gets told rather than discovering it in output.
//
// We only look at command *literals*. A `$cmd` built up elsewhere is the raw
// form by design, and we have no interpolation to point at anyway.
func (c *RadCheckerImpl) addShellInterpolationQuoteErrors(d *[]Diagnostic) {
	if c.ast == nil {
		return
	}

	walkAST(c.ast, func(node rl.Node) {
		lit, ok := shellCommandLiteral(node)
		if !ok || lit.Simple {
			return
		}

		for _, seg := range quotedInterpolations(lit) {
			msg := "Quotes around this interpolation end up in the argument itself"
			suggestion := "Remove them - Rad quotes shell interpolations for you."
			diag := NewDiagnosticErrorFromSpan(seg.Span(), c.src, msg, rl.ErrShellInterpolationQuoted)
			diag.Suggestion = &suggestion
			*d = append(*d, diag)
		}
	})
}

// shellCommandLiteral returns the command literal of a shell invocation in
// either form. Both quote their interpolations identically, so anything
// checking command text has to look at both or it silently covers half the
// language.
func shellCommandLiteral(node rl.Node) (*rl.LitString, bool) {
	var cmd rl.Node
	switch n := node.(type) {
	case *rl.Shell:
		cmd = n.Cmd
	case *rl.ShellExpr:
		cmd = n.Cmd
	default:
		return nil, false
	}
	lit, ok := cmd.(*rl.LitString)
	return lit, ok
}

// quotedInterpolations returns the interpolation segments of a command literal
// that sit inside a shell quote the script wrote itself.
//
// This tracks quote state across the literal text rather than only checking the
// characters either side, so it also catches `"some text {x}"`, where the value
// is quoted along with a literal prefix.
func quotedInterpolations(lit *rl.LitString) []rl.StringSegment {
	var found []rl.StringSegment
	var quote byte // 0, '\'' or '"'

	for _, seg := range lit.Segments {
		if !seg.IsLiteral {
			if quote != 0 {
				found = append(found, seg)
			}
			continue
		}

		for k := 0; k < len(seg.Text); k++ {
			ch := seg.Text[k]
			switch {
			case quote == '\'':
				// Nothing is special inside single quotes except the closer.
				if ch == '\'' {
					quote = 0
				}
			case ch == '\\':
				// Escapes the next character, in double quotes and bare alike.
				k++
			case quote == '"':
				if ch == '"' {
					quote = 0
				}
			case ch == '\'' || ch == '"':
				quote = ch
			}
		}
	}
	return found
}

// Check 11: Rad block options that have no effect in certain contexts.
//   - 'insecure' and 'quiet' only apply to URL sources (string); they have no
//     effect on list/map or no-source rad blocks.
//   - 'noprint' on a no-source rad block is a no-op because the save/restore
//     pattern undoes all mutations when the block returns.
//
// We can only statically detect the no-source case (Source == nil).
// When a source expression exists, we can't know at compile time whether
// it resolves to a URL or list/map, and both code paths are legitimate,
// so we don't warn in that case.
func (c *RadCheckerImpl) addRadOptionNoEffectWarnings(d *[]Diagnostic) {
	if c.ast == nil {
		return
	}

	walkAST(c.ast, func(node rl.Node) {
		radBlock, ok := node.(*rl.RadBlock)
		if !ok || radBlock.Source != nil {
			return
		}

		for _, stmt := range radBlock.Stmts {
			opt, ok := stmt.(*rl.RadOption)
			if !ok {
				continue
			}
			switch opt.Keyword {
			case rl.KEYWORD_INSECURE:
				msg := "'insecure' has no effect without a URL source"
				*d = append(*d, NewDiagnosticWarnFromSpan(opt.Span(), c.src, msg, rl.ErrRadOptionNoEffect))
			case rl.KEYWORD_QUIET:
				msg := "'quiet' has no effect without a URL source"
				*d = append(*d, NewDiagnosticWarnFromSpan(opt.Span(), c.src, msg, rl.ErrRadOptionNoEffect))
			case rl.KEYWORD_NOPRINT:
				msg := "'noprint' has no effect without a source (mutations are not preserved)"
				*d = append(*d, NewDiagnosticWarnFromSpan(opt.Span(), c.src, msg, rl.ErrRadOptionNoEffect))
			}
		}
	})
}

// Check 13: Interpolation of a constant literal.
//
// `{4}` interpolates the integer literal 4, which is exactly what the
// author would have written anyway - so the interpolation carries no
// information. The reason this earns a warning rather than a style hint
// is `"\d{4}"`: a regex quantifier is a valid interpolation, so it
// silently becomes `\d4` with no error anywhere. Multi-part quantifiers
// (`{2,3}`) already fail to parse, so flagging the single-token form
// closes the last silent hole in that family.
//
// The rule is deliberately syntactic: we fire when the expression *node*
// is a literal, not when it merely evaluates to a constant. `{x}` with
// `x = 4` stays quiet. Anything wider needs const-folding, which buys
// false positives in a diagnostic tier that is already fighting for
// trust.
func (c *RadCheckerImpl) addConstantInterpolationWarnings(d *[]Diagnostic) {
	if c.ast == nil {
		return
	}

	walkAST(c.ast, func(node rl.Node) {
		str, ok := node.(*rl.LitString)
		if !ok || str.Simple {
			return
		}

		// Iterate Segments rather than Children(): the child list also
		// carries Format.Padding and Format.Precision, which are int
		// literals on every padded format spec ("{v:<12}").
		for _, seg := range str.Segments {
			if seg.IsLiteral || !isConstantScalarLiteral(seg.Expr) {
				continue
			}
			// A format spec is the effect: "{'Name':<10}" is how a padded
			// table header gets written.
			if seg.Format != nil {
				continue
			}
			literal := safeSlice(c.src, seg.Expr.Span().StartByte, seg.Expr.Span().EndByte)
			msg := "Interpolating the literal " + truncate(literal, 20) + " has no effect"
			suggestion := "Write the value directly, or escape a literal brace as '\\{'."
			*d = append(*d, NewDiagnosticWarnFromSpanWithSuggestion(
				seg.Span(), c.src, msg, rl.ErrConstantInterpolation, suggestion))
		}
	})
}

// isConstantScalarLiteral reports whether node is a literal whose value
// is fixed at parse time. Collections are excluded: their elements need
// not be constant. An interpolated string is excluded for the same
// reason - only `Simple` strings have a parse-time value.
//
// The switch-case analysis has two cousins of this test that carry
// per-kind payloads rather than a bare bool: caseLiteralKey and
// caseKeyDisplayText, both in type_check.go.
func isConstantScalarLiteral(node rl.Node) bool {
	switch v := node.(type) {
	case *rl.LitInt, *rl.LitFloat, *rl.LitBool:
		return true
	case *rl.LitString:
		return v.Simple
	}
	return false
}

func (c *RadCheckerImpl) validateAssignmentTargetAST(node rl.Node, d *[]Diagnostic) {
	if node == nil {
		return
	}

	switch node.(type) {
	case *rl.Identifier, *rl.VarPath:
		// Valid assignment targets
		return
	case *rl.LitInt, *rl.LitFloat, *rl.LitString, *rl.LitBool, *rl.LitNull:
		content := safeSlice(c.src, node.Span().StartByte, node.Span().EndByte)
		msg := "Cannot assign to literal '" + truncate(content, 20) + "'"
		*d = append(*d, NewDiagnosticErrorFromSpan(node.Span(), c.src, msg, rl.ErrInvalidAssignmentTarget))
	case *rl.Call:
		msg := "Cannot assign to function call result"
		*d = append(*d, NewDiagnosticErrorFromSpan(node.Span(), c.src, msg, rl.ErrInvalidAssignmentTarget))
	case *rl.OpBinary, *rl.Ternary:
		msg := "Cannot assign to expression"
		*d = append(*d, NewDiagnosticErrorFromSpan(node.Span(), c.src, msg, rl.ErrInvalidAssignmentTarget))
	default:
		content := safeSlice(c.src, node.Span().StartByte, node.Span().EndByte)
		msg := "Cannot assign to '" + truncate(content, 20) + "'"
		*d = append(*d, NewDiagnosticErrorFromSpan(node.Span(), c.src, msg, rl.ErrInvalidAssignmentTarget))
	}
}

// Check 13: command block coherence.
//
// The grammar deliberately accepts shapes that mean nothing - a command with no
// `calls` and no sub-commands, one with both, `default` on a namespace, two
// defaults among siblings - so that these can be reported here with a span and
// a message rather than as "Invalid syntax" at a dedent. Forgetting `calls` is
// the likeliest first mistake anyone writing a command makes, and the parser
// has nothing useful to say about it.
//
// Sibling context is what makes this a level-aware recursion rather than a
// WalkCmds: whether a `default` is a duplicate cannot be told from the block
// itself.
func (c *RadCheckerImpl) addCommandBlockErrors(d *[]Diagnostic) {
	if c.ast == nil {
		return
	}

	var checkLevel func(cmds []*rl.CmdBlock)
	checkLevel = func(cmds []*rl.CmdBlock) {
		var firstDefault *rl.CmdBlock
		for _, cmd := range cmds {
			switch {
			case cmd.IsNamespace() && cmd.Callback != nil:
				*d = append(*d, NewDiagnosticErrorFromSpan(cmd.Callback.Span_, c.src,
					"'"+cmd.Name+"' has sub-commands, so it routes rather than runs",
					rl.ErrNamespaceHasCallback).
					WithSuggestion("Remove 'calls', or move it to a sub-command."))
			case !cmd.IsNamespace() && cmd.Callback == nil:
				*d = append(*d, NewDiagnosticErrorFromSpan(cmd.Span(), c.src,
					"Command '"+cmd.Name+"' does nothing",
					rl.ErrCommandMissingCallback).
					WithSuggestion("Add a 'calls' line naming what to run, or nested command blocks to route to."))
			}

			if cmd.IsDefault() {
				switch {
				case cmd.IsNamespace():
					*d = append(*d, NewDiagnosticErrorFromSpan(*cmd.DefaultSpan, c.src,
						"'"+cmd.Name+"' has sub-commands, so it cannot be the default",
						rl.ErrDefaultOnNamespace).
						WithSuggestion("Mark one of its sub-commands instead."))
				case firstDefault != nil:
					*d = append(*d, NewDiagnosticErrorFromSpan(*cmd.DefaultSpan, c.src,
						"'"+firstDefault.Name+"' is already the default at this level",
						rl.ErrMultipleDefaultCommands).
						WithSuggestion("Only one command per level can run when none is named."))
				default:
					firstDefault = cmd
				}
			}

			checkLevel(cmd.SubCmds)
		}
	}
	checkLevel(c.ast.Cmds)
}

// Check 14: constraints an arg's type cannot honor.
//
// The grammar accepts any constraint on any arg, so `scores int[]` can carry an
// `enum` and `age int` can carry a `regex`. Until now those were parsed, stored
// and then silently dropped - the script looked like it validated its input and
// did not. Rejecting the declaration is the honest answer: a constraint that
// cannot be applied is a mistake in the script, not a preference.
//
// Command blocks carry their own copies of these maps, so this recurses rather
// than only reading the top-level args block.
func (c *RadCheckerImpl) addArgConstraintErrors(d *[]Diagnostic) {
	if c.ast == nil {
		return
	}

	if c.ast.Args != nil {
		c.checkArgConstraints(c.ast.Args.Decls, c.ast.Args.EnumConstraints,
			c.ast.Args.RegexConstraints, c.ast.Args.RangeConstraints,
			c.ast.Args.LenConstraints, d)
	}

	var walk func(cmds []*rl.CmdBlock)
	walk = func(cmds []*rl.CmdBlock) {
		for _, cmd := range cmds {
			c.checkArgConstraints(cmd.Decls, cmd.EnumConstraints,
				cmd.RegexConstraints, cmd.RangeConstraints,
				cmd.LenConstraints, d)
			walk(cmd.SubCmds)
		}
	}
	walk(c.ast.Cmds)
}

// Relational constraints that name an arg nobody declared.
//
// `requires`, `excludes` and their `mutually` forms name other args. A typo, or
// any name that isn't an arg, used to pass here and then fail every run with
// "Undefined flag". A constraint may name an arg by its script name or, for a
// renamed arg, its external name. A command's constraints may also name args it
// inherits from the namespaces above it and from the top-level args block.
func (c *RadCheckerImpl) addRelationalConstraintNameErrors(d *[]Diagnostic) {
	if c.ast == nil {
		return
	}

	var topLevel []rl.ArgDecl
	if c.ast.Args != nil {
		topLevel = c.ast.Args.Decls
		c.checkRelationNames(topLevel, c.ast.Args.Requirements, c.ast.Args.Exclusions, d)
	}

	var walk func(cmds []*rl.CmdBlock, inherited []rl.ArgDecl)
	walk = func(cmds []*rl.CmdBlock, inherited []rl.ArgDecl) {
		for _, cmd := range cmds {
			inScope := append(append([]rl.ArgDecl{}, inherited...), cmd.Decls...)
			c.checkRelationNames(inScope, cmd.Requirements, cmd.Exclusions, d)
			walk(cmd.SubCmds, inScope)
		}
	}
	walk(c.ast.Cmds, topLevel)
}

func (c *RadCheckerImpl) checkRelationNames(
	inScope []rl.ArgDecl,
	requirements, exclusions []rl.ArgRelation,
	d *[]Diagnostic,
) {
	declared := make(map[string]bool, 2*len(inScope))
	scriptNames := make([]string, 0, len(inScope))
	for _, decl := range inScope {
		declared[decl.Name] = true
		declared[decl.ExternalName()] = true
		scriptNames = append(scriptNames, decl.Name)
	}

	for _, rel := range append(append([]rl.ArgRelation{}, requirements...), exclusions...) {
		for _, name := range append([]string{rel.Arg}, rel.Related...) {
			if declared[name] {
				continue
			}
			diag := NewDiagnosticErrorFromSpan(rel.Span_, c.src,
				"'"+name+"' is not a declared arg", rl.ErrUndeclaredConstraintArg)
			if didYouMean := formatDidYouMean(findSimilarInSet(scriptNames, name, 3)); didYouMean != "" {
				diag = diag.WithSuggestion(didYouMean)
			}
			*d = append(*d, diag)
		}
	}
}

func (c *RadCheckerImpl) checkArgConstraints(
	decls []rl.ArgDecl,
	enums map[string]*rl.ArgEnumConstraint,
	regexes map[string]*rl.ArgRegexConstraint,
	ranges map[string]*rl.ArgRangeConstraint,
	lens map[string]*rl.ArgLenConstraint,
	d *[]Diagnostic,
) {
	typeByName := make(map[string]string, len(decls))
	declByName := make(map[string]rl.ArgDecl, len(decls))
	for _, decl := range decls {
		typeByName[decl.Name] = baseArgTypeName(decl.TypeName)
		declByName[decl.Name] = decl
	}

	// Collected rather than appended directly: these come from maps, so without
	// a sort the diagnostics would come out in a different order run to run.
	var found []Diagnostic

	// A constraint naming an arg that was never declared is a separate problem,
	// already reported elsewhere - say nothing about its type here.
	report := func(name string, span rl.Span, constraint, article, wants string) {
		base, declared := typeByName[name]
		if !declared || base == "" {
			return
		}
		if constraintSuitsType(constraint, base) {
			return
		}
		found = append(found, NewDiagnosticErrorFromSpanWithSuggestion(span, c.src,
			"'"+name+"' is "+base+", so "+article+" "+constraint+" constraint cannot apply",
			rl.ErrConstraintTypeMismatch, wants))
	}

	for name, con := range enums {
		report(name, con.Span_, "enum", "an", "Enum constraints need a str arg.")
	}
	for name, con := range regexes {
		report(name, con.Span_, "regex", "a", "Regex constraints need a str arg.")
	}
	for name, con := range ranges {
		report(name, con.Span_, "range", "a", "Range constraints need an int or float arg.")
	}

	// len counts values, so unlike the others it turns on how many the arg can
	// hold rather than what type it holds.
	for name, con := range lens {
		decl, declared := declByName[name]
		if !declared || decl.IsVariadic || strings.HasSuffix(decl.TypeName, "[]") {
			continue
		}
		found = append(found, NewDiagnosticErrorFromSpanWithSuggestion(con.Span_, c.src,
			"'"+name+"' holds one value, so a len constraint cannot apply",
			rl.ErrConstraintTypeMismatch,
			"len needs a list ("+decl.TypeName+"[]) or a variadic (*"+name+")."))
	}

	found = append(found, c.argDefaultIssues(decls, enums, regexes, ranges, lens)...)

	sort.Slice(found, func(i, j int) bool {
		a, b := found[i].Range.Start, found[j].Range.Start
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Character < b.Character
	})
	*d = append(*d, found...)
}

// baseArgTypeName reduces a declared type to the element type its constraints
// apply to: "int[]" and "int?" are both "int", because a constraint on a list
// constrains each element.
func baseArgTypeName(typeName string) string {
	base := strings.TrimSuffix(typeName, "[]")
	base = strings.TrimSuffix(base, "?")
	base = strings.TrimSuffix(base, "[]")
	return base
}

func constraintSuitsType(constraint, base string) bool {
	switch constraint {
	case "enum", "regex":
		return base == rl.T_STR
	case "range":
		return base == rl.T_INT || base == rl.T_FLOAT
	}
	return true
}
