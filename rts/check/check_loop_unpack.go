package check

import (
	"fmt"

	"github.com/amterp/rad/rts/rl"
)

// checkLoopUnpack reports a for loop (or list comprehension) whose variables
// cannot unpack the iterable's elements, which the runtime rejects with
// RAD20033 on the first iteration.
//
// With two or more variables, each element of a list or str must be a list
// holding at least that many values; a map takes at most two (key, value).
// This only fires when the static type proves the unpack fails for every
// possible element. A list of unknown length, an any/dynamic element, or a
// union with any arm that could unpack all stay quiet: a false error here
// would block a script that runs.
//
// It doesn't apply to `a, b = xs`, which pads missing targets with null
// rather than failing.
func (tc *typeChecker) checkLoopUnpack(numVars int, iter rl.Node, iterType rl.TypingT) {
	if numVars < 2 || iterType == nil {
		return
	}

	if isMapIteration(iterType) {
		if numVars > 2 {
			tc.addLoopUnpackIssue(iter, rl.ErrLoopUnpackArity,
				fmt.Sprintf("A map loop takes at most 2 variables (key, value), not %d", numVars),
				"Iterate over the map's keys and values with `for key, value in map`.")
		}
		return
	}

	if k, ok := literalRowsShorterThan(iter, numVars); ok {
		tc.addLoopUnpackIssue(iter, rl.ErrLoopUnpackArity,
			fmt.Sprintf("Each element has %s, but the loop unpacks %d", pluralValues(k), numVars),
			"Unpack fewer variables, or iterate over rows that hold enough values.")
		return
	}

	elem := loopElementType(iterType)
	arms := unionArms(elem)
	scalarAll, shortest := true, -1
	for _, arm := range arms {
		switch fate := unpackFate(arm, numVars); fate.kind {
		case unpackMayWork:
			return
		case unpackTooShort:
			scalarAll = false
			if shortest < 0 || fate.length < shortest {
				shortest = fate.length
			}
		}
	}

	if scalarAll {
		// Two variables over plain values is the pre-v0.7 index-first loop;
		// over maps it's more likely a missing field access.
		hint := rl.HintForLoopMigration
		if !allPrimitive(arms) {
			hint = "Use one loop variable - each element is a single value, not a list."
		}
		tc.addLoopUnpackIssue(iter, rl.ErrLoopUnpackScalar,
			fmt.Sprintf("Cannot unpack %s into %d values", elem.Name(), numVars), hint)
		return
	}
	if len(arms) == 1 {
		tc.addLoopUnpackIssue(iter, rl.ErrLoopUnpackArity,
			fmt.Sprintf("Each element has %s, but the loop unpacks %d", pluralValues(shortest), numVars),
			"Unpack fewer variables, or iterate over rows that hold enough values.")
		return
	}
	// A mix of scalar and too-short arms fails either way; describe it by type.
	tc.addLoopUnpackIssue(iter, rl.ErrLoopUnpackArity,
		fmt.Sprintf("Cannot unpack %s into %d values", elem.Name(), numVars),
		"Unpack fewer variables, or iterate over rows that hold enough values.")
}

type unpackFateKind int

const (
	unpackMayWork unpackFateKind = iota
	unpackScalar
	unpackTooShort
)

type unpackFateT struct {
	kind   unpackFateKind
	length int // for unpackTooShort
}

// unpackFate decides what unpacking one element type into n variables does at
// runtime: the element must be a list with at least n values.
func unpackFate(t rl.TypingT, n int) unpackFateT {
	switch tt := t.(type) {
	case *rl.TypingTupleT:
		if k := len(tt.Types()); k < n {
			return unpackFateT{kind: unpackTooShort, length: k}
		}
		return unpackFateT{kind: unpackMayWork}
	case *rl.TypingOptionalT:
		// null can't unpack, so this fails exactly when the inner type does.
		return unpackFate(tt.Inner(), n)
	case *rl.TypingStrT, *rl.TypingStrEnumT, *rl.TypingIntT, *rl.TypingFloatT,
		*rl.TypingBoolT, *rl.TypingNullT, *rl.TypingMapT, *rl.TypingAnyMapT,
		*rl.TypingStructT, *rl.TypingFnT:
		return unpackFateT{kind: unpackScalar}
	}
	// Lists of unknown length, any, dynamic, never, the error type, and
	// anything new: no proof, so no report.
	return unpackFateT{kind: unpackMayWork}
}

func allPrimitive(types []rl.TypingT) bool {
	for _, t := range types {
		if o, ok := t.(*rl.TypingOptionalT); ok {
			t = o.Inner()
		}
		switch t.(type) {
		case *rl.TypingStrT, *rl.TypingStrEnumT, *rl.TypingIntT, *rl.TypingFloatT,
			*rl.TypingBoolT, *rl.TypingNullT:
		default:
			return false
		}
	}
	return true
}

// literalRowsShorterThan catches `for a, b, c in [[1, 2], [3, 4]]`, where the
// type system has already widened each row to a list of unknown length. It
// reports the longest row when every row is a list literal shorter than n.
func literalRowsShorterThan(iter rl.Node, n int) (int, bool) {
	list, ok := iter.(*rl.LitList)
	if !ok || len(list.Elements) == 0 {
		return 0, false
	}
	longest := 0
	for _, e := range list.Elements {
		row, ok := e.(*rl.LitList)
		if !ok || len(row.Elements) >= n {
			return 0, false
		}
		if len(row.Elements) > longest {
			longest = len(row.Elements)
		}
	}
	return longest, true
}

func (tc *typeChecker) addLoopUnpackIssue(at rl.Node, code rl.Error, msg, suggestion string) {
	tc.info.Issues = append(tc.info.Issues, BindIssue{
		Span:       at.Span(),
		Severity:   IssueError,
		Code:       code,
		Message:    msg,
		Suggestion: suggestion,
	})
}

func pluralValues(n int) string {
	if n == 1 {
		return "1 value"
	}
	return fmt.Sprintf("%d values", n)
}
