package check

import (
	"errors"
	"fmt"
	"regexp"
	"regexp/syntax"
	"strconv"
	"strings"

	"github.com/amterp/rad/rts/rl"
)

// argDefaultIssues checks each arg's literal default against the constraints
// declared on that same arg.
//
// A str default that fails its own enum or regex stops every run at arg
// registration, `--help` included, while check used to pass it. Range and len
// defaults are not validated at registration, so those scripts run - but with a
// default the script would reject if a user typed it, which makes the
// constraint a claim the script itself breaks. Both are mistakes in the script,
// so both are errors.
//
// Only the pre-parsed literal defaults are checked. The grammar allows nothing
// else in an args block, so nothing dynamic is skipped silently.
func (c *RadCheckerImpl) argDefaultIssues(
	decls []rl.ArgDecl,
	enums map[string]*rl.ArgEnumConstraint,
	regexes map[string]*rl.ArgRegexConstraint,
	ranges map[string]*rl.ArgRangeConstraint,
	lens map[string]*rl.ArgLenConstraint,
) []Diagnostic {
	var found []Diagnostic
	violation := func(at rl.Span, msg string) {
		found = append(found, NewDiagnosticErrorFromSpanWithSuggestion(at, c.src, msg,
			rl.ErrArgDefaultViolatesConstraint,
			"Change the default so it satisfies the constraint, or relax the constraint."))
	}

	for _, decl := range decls {
		base := baseArgTypeName(decl.TypeName)
		strs := defaultStrings(decl)
		nums := defaultNumbers(decl)

		if con, ok := enums[decl.Name]; ok && constraintSuitsType("enum", base) {
			for i, v := range strs {
				if !containsStr(con.Values, v) {
					violation(defaultElemSpan(decl, i), fmt.Sprintf(
						"Default %s is not one of the enum values", quoteDefault(v)))
				}
			}
		}

		if con, ok := regexes[decl.Name]; ok && constraintSuitsType("regex", base) {
			re, err := regexp.Compile(con.Value)
			if err != nil {
				found = append(found, NewDiagnosticErrorFromSpanWithSuggestion(con.Span_, c.src,
					"Invalid regex constraint: "+regexErrReason(err), rl.ErrInvalidRegex,
					"Fix the pattern - every run fails while it doesn't compile."))
			} else {
				// Unanchored, like the runtime: "12a" satisfies [0-9]{2}.
				for i, v := range strs {
					if !re.MatchString(v) {
						violation(defaultElemSpan(decl, i), fmt.Sprintf(
							"Default %s does not match the regex constraint", quoteDefault(v)))
					}
				}
			}
		}

		if con, ok := ranges[decl.Name]; ok && constraintSuitsType("range", base) {
			for i, v := range nums {
				if !inInterval(v, con.Min, con.Max, con.OpenerToken, con.CloserToken) {
					violation(defaultElemSpan(decl, i), fmt.Sprintf(
						"Default %s is outside the range %s",
						formatNum(v), intervalText(con.OpenerToken, con.CloserToken, con.Min, con.Max)))
				}
			}
		}

		if con, ok := lens[decl.Name]; ok && decl.Default != nil {
			if count, isList := defaultListLen(decl); isList {
				lo, hi := int64PtrToFloat(con.Min), int64PtrToFloat(con.Max)
				if !inInterval(float64(count), lo, hi, con.OpenerToken, con.CloserToken) {
					violation(decl.Default.Span(), fmt.Sprintf(
						"Default has %d %s, outside the len %s", count, pluralValue(count),
						intervalText(con.OpenerToken, con.CloserToken, lo, hi)))
				}
			}
		}
	}
	return found
}

// defaultStrings returns a str arg's default, or each element of a str list
// default; nil when there is no str default.
func defaultStrings(decl rl.ArgDecl) []string {
	if decl.DefaultString != nil {
		return []string{*decl.DefaultString}
	}
	if decl.DefaultStringList != nil {
		return *decl.DefaultStringList
	}
	return nil
}

// defaultNumbers returns a numeric arg's default, or each element of a numeric
// list default, as float64 - ra compares int bounds the same way.
func defaultNumbers(decl rl.ArgDecl) []float64 {
	switch {
	case decl.DefaultInt != nil:
		return []float64{float64(*decl.DefaultInt)}
	case decl.DefaultFloat != nil:
		return []float64{*decl.DefaultFloat}
	case decl.DefaultIntList != nil:
		out := make([]float64, len(*decl.DefaultIntList))
		for i, v := range *decl.DefaultIntList {
			out[i] = float64(v)
		}
		return out
	case decl.DefaultFloatList != nil:
		return *decl.DefaultFloatList
	}
	return nil
}

func defaultListLen(decl rl.ArgDecl) (int, bool) {
	switch {
	case decl.DefaultStringList != nil:
		return len(*decl.DefaultStringList), true
	case decl.DefaultIntList != nil:
		return len(*decl.DefaultIntList), true
	case decl.DefaultFloatList != nil:
		return len(*decl.DefaultFloatList), true
	case decl.DefaultBoolList != nil:
		return len(*decl.DefaultBoolList), true
	}
	return 0, false
}

// defaultElemSpan points at the i-th element of a list default, so a long list
// underlines the one bad value; a scalar default is underlined whole.
func defaultElemSpan(decl rl.ArgDecl, i int) rl.Span {
	if list, ok := decl.Default.(*rl.LitList); ok && i < len(list.Elements) {
		return list.Elements[i].Span()
	}
	return decl.Default.Span()
}

// inInterval applies the args-block interval notation: '[' and ']' include the
// bound, '(' and ')' exclude it, and a nil bound is open.
func inInterval(v float64, min, max *float64, opener, closer string) bool {
	if min != nil && (v < *min || (opener != "[" && v == *min)) {
		return false
	}
	if max != nil && (v > *max || (closer != "]" && v == *max)) {
		return false
	}
	return true
}

func intervalText(opener, closer string, min, max *float64) string {
	bound := func(b *float64) string {
		if b == nil {
			return ""
		}
		return formatNum(*b)
	}
	sep := ", "
	if max == nil {
		sep = ","
	}
	return opener + bound(min) + sep + bound(max) + closer
}

func int64PtrToFloat(p *int64) *float64 {
	if p == nil {
		return nil
	}
	f := float64(*p)
	return &f
}

// regexErrReason drops Go's "error parsing regexp:" prefix and the echoed
// pattern, which the diagnostic already underlines.
func regexErrReason(err error) string {
	var se *syntax.Error
	if errors.As(err, &se) {
		return string(se.Code)
	}
	return err.Error()
}

func formatNum(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func quoteDefault(v string) string {
	return `"` + strings.ReplaceAll(v, `"`, `\"`) + `"`
}

func containsStr(values []string, v string) bool {
	for _, s := range values {
		if s == v {
			return true
		}
	}
	return false
}

func pluralValue(n int) string {
	if n == 1 {
		return "value"
	}
	return "values"
}
