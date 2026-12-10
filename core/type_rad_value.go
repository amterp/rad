package core

import (
	"fmt"
	"math"
	"strconv"

	"github.com/amterp/rad/rts/rl"
)

// used to internally delete things e.g. vars from env, but also empty returns. too much? subtle bugs?
var VOID_SENTINEL = RadValue{Val: 0x0}

// RequireNonVoid emits ErrVoidValue if v is VOID_SENTINEL.
func (v RadValue) RequireNonVoid(i *Interpreter, node rl.Node) RadValue {
	if v == VOID_SENTINEL {
		i.emitError(rl.ErrVoidValue, node, "Cannot use void value in expression")
	}
	return v
}

type RadValue struct {
	// int64, float64, RadString, bool stored as values
	// collections (lists, maps) stored as pointers
	// lists are *RadList
	// maps are *RadMap
	// functions are RadFn
	// nulls are RadNull
	// errors are *RadError
	Val interface{}
}

func (v RadValue) Type() rl.RadType {
	switch v.Val.(type) {
	case int64:
		return rl.RadIntT
	case float64:
		return rl.RadFloatT
	case RadString:
		return rl.RadStrT
	case bool:
		return rl.RadBoolT
	case *RadList:
		return rl.RadListT
	case *RadMap:
		return rl.RadMapT
	case RadFn:
		return rl.RadFnT // todo add to equals, hash in this file
	case RadNull:
		return rl.RadNullT
	case *RadError:
		return rl.RadErrorT
	default:
		panic(fmt.Sprintf("Bug! Unhandled Rad type in Type: '%T'", v.Val))
	}
}

func (v RadValue) IsNull() bool {
	return v.Val == RAD_NULL
}

func (v RadValue) Index(i *Interpreter, node rl.Node, key RadValue) RadValue {
	switch coerced := v.Val.(type) {
	case RadString:
		idx := key.RequireInt(i, node)
		corrected := CalculateCorrectedIndex(idx, coerced.Len(), false)
		if corrected < 0 || corrected >= coerced.Len() {
			ErrIndexOutOfBounds(i, node, idx, coerced.Len())
		}
		return newRadValue(i, node, coerced.IndexAt(corrected))
	case *RadList:
		idx := key.RequireInt(i, node)
		corrected := CalculateCorrectedIndex(idx, coerced.Len(), false)
		if corrected < 0 || corrected >= coerced.Len() {
			ErrIndexOutOfBounds(i, node, idx, coerced.Len())
		}
		return coerced.Values[corrected]
	case *RadMap:
		key.RequireNotType(i, node, "Map keys cannot be null", rl.RadNullT)
		return coerced.GetByKey(i, node, key)
	case RadNull:
		errVal := newRadValue(i, node,
			NewErrorStrf("Cannot index into null").SetCode(rl.ErrCannotIndex))
		i.NewRadPanic(node, errVal).Panic()
		panic(UNREACHABLE)
	default:
		i.emitErrorf(rl.ErrCannotIndex, node, "Indexing not supported for %s", TypeAsString(v))
		panic(UNREACHABLE)
	}
}

func (v RadValue) RequireInt(i *Interpreter, node rl.Node) int64 {
	switch coerced := v.Val.(type) {
	case int64:
		return coerced
	default:
		i.emitErrorf(rl.ErrTypeMismatch, node, "Expected int, got %q: %s", TypeAsString(v), ToPrintable(v))
		panic(UNREACHABLE)
	}
}

func (v RadValue) RequireIntAllowingBool(i *Interpreter, node rl.Node) int64 {
	switch coerced := v.Val.(type) {
	case int64:
		return coerced
	case bool:
		if coerced {
			return 1
		}
		return 0
	default:
		i.emitErrorf(rl.ErrTypeMismatch, node, "Expected int, got %q: %s", TypeAsString(v), ToPrintable(v))
		panic(UNREACHABLE)
	}
}

func (v RadValue) RequireStr(i *Interpreter, node rl.Node) RadString {
	if str, ok := v.TryGetStr(); ok {
		return str
	}
	i.emitErrorf(rl.ErrTypeMismatch, node, "Expected string, got %q: %s", TypeAsString(v), ToPrintable(v))
	panic(UNREACHABLE)
}

func (v RadValue) TryGetStr() (RadString, bool) {
	if str, ok := v.Val.(RadString); ok {
		return str, true
	}
	return NewRadString(""), false
}

func (v RadValue) RequireList(i *Interpreter, node rl.Node) *RadList {
	if list, ok := v.TryGetList(); ok {
		return list
	}
	i.emitErrorf(rl.ErrTypeMismatch, node, "Expected list, got %q: %s", TypeAsString(v), ToPrintable(v))
	panic(UNREACHABLE)
}

func (v RadValue) TryGetList() (*RadList, bool) {
	if list, ok := v.Val.(*RadList); ok {
		return list, true
	}
	return nil, false
}

func (v RadValue) RequireBool(i *Interpreter, node rl.Node) bool {
	if b, ok := v.TryGetBool(); ok {
		return b
	}
	i.emitErrorf(rl.ErrTypeMismatch, node, "Expected bool, got %q: %s", TypeAsString(v), ToPrintable(v))
	panic(UNREACHABLE)
}

func (v RadValue) TryGetBool() (bool, bool) {
	if b, ok := v.Val.(bool); ok {
		return b, true
	}
	return false, false
}

func (v RadValue) RequireMap(i *Interpreter, node rl.Node) *RadMap {
	if b, ok := v.TryGetMap(); ok {
		return b
	}
	i.emitErrorf(rl.ErrTypeMismatch, node, "Expected map, got %q: %s", TypeAsString(v), ToPrintable(v))
	panic(UNREACHABLE)
}

func (v RadValue) TryGetMap() (*RadMap, bool) {
	if m, ok := v.Val.(*RadMap); ok {
		return m, true
	}
	return nil, false
}

func (v RadValue) RequireFn(i *Interpreter, node rl.Node) RadFn {
	if fn, ok := v.TryGetFn(); ok {
		return fn
	}
	i.emitErrorf(rl.ErrTypeMismatch, node, "Expected function, got %q: %s", TypeAsString(v), ToPrintable(v))
	panic(UNREACHABLE)
}

func (v RadValue) TryGetFn() (RadFn, bool) {
	if fn, ok := v.Val.(RadFn); ok {
		return fn, true
	}
	var zero RadFn
	return zero, false
}

func (v RadValue) RequireError(i *Interpreter, node rl.Node) *RadError {
	if err, ok := v.TryGetError(); ok {
		return err
	}
	i.emitErrorf(rl.ErrTypeMismatch, node, "Expected error, got %q: %s", TypeAsString(v), ToPrintable(v))
	panic(UNREACHABLE)
}

func (v RadValue) TryGetError() (*RadError, bool) {
	if err, ok := v.Val.(*RadError); ok {
		return err, true
	}
	return nil, false
}

func (v RadValue) TryGetFloatAllowingInt() (float64, bool) {
	switch coerced := v.Val.(type) {
	case int64:
		return float64(coerced), true
	case float64:
		return coerced, true
	default:
		return 0, false
	}
}

func (v RadValue) RequireFloatAllowingInt(i *Interpreter, node rl.Node) float64 {
	if f, ok := v.TryGetFloatAllowingInt(); ok {
		return f
	}
	i.emitErrorf(rl.ErrTypeMismatch, node, "Expected float, got %q: %s", TypeAsString(v), ToPrintable(v))
	panic(UNREACHABLE)
}

func (v RadValue) IsError() bool {
	_, ok := v.Val.(*RadError)
	return ok
}

func (v RadValue) ModifyByKey(i *Interpreter, node rl.Node, key RadValue, rightValue RadValue) {
	switch coerced := v.Val.(type) {
	case *RadList:
		rawIdx := key.RequireInt(i, node)
		idx := CalculateCorrectedIndex(rawIdx, coerced.Len(), false)
		if idx < 0 || idx >= int64(len(coerced.Values)) {
			ErrIndexOutOfBounds(i, node, rawIdx, coerced.Len())
		}
		if rightValue == VOID_SENTINEL {
			coerced.Values = append(coerced.Values[:idx], coerced.Values[idx+1:]...)
		} else {
			coerced.Values[idx] = rightValue
		}
	case *RadMap:
		key.RequireNotType(i, node, "Map keys cannot be null", rl.RadNullT)
		coerced.Set(key, rightValue)
	default:
		i.emitErrorf(rl.ErrCannotAssign, node, "Cannot modify indices for type '%s'", TypeAsString(v))
		panic(UNREACHABLE)
	}
}

func (v RadValue) Hash() string {
	// Type prefixes prevent cross-type collisions (e.g. int 1 vs string "1").
	// Numbers share "n:" so int/float equivalence (1 == 1.0) is preserved.
	// Errors share "s:" with strings, matching Equals semantics.
	switch val := v.Val.(type) {
	case RadString:
		return "s:" + val.Plain()
	case int64:
		return "n:" + fmt.Sprintf("%d", val)
	case float64:
		// Whole-number floats hash as int so e.g. 2.0 and 2 share a hash.
		// Round-trip check ensures no precision loss near int64 boundaries.
		if val == math.Trunc(val) && !math.IsInf(val, 0) && !math.IsNaN(val) {
			asInt := int64(val)
			if float64(asInt) == val {
				return "n:" + fmt.Sprintf("%d", asInt)
			}
		}
		return "n:" + strconv.FormatFloat(val, 'g', -1, 64)
	case bool:
		if val {
			return "b:true"
		}
		return "b:false"
	case *RadError:
		return "s:" + val.Hash()
	default:
		panic(fmt.Sprintf("Cannot key on a %s", TypeAsString(v)))
	}
}

// GoMapKey returns a plain string representation suitable for Go map keys
// (e.g. JSON serialization). Unlike Hash(), it has no type prefix.
// Note: since Go maps / JSON require string keys, maps with distinct Rad keys
// that share a string representation (e.g. int 1 and string "1") will collide
// in the Go map. This is an inherent limitation of the target format.
func (v RadValue) GoMapKey() string {
	switch val := v.Val.(type) {
	case RadString:
		return val.Plain()
	case int64:
		return fmt.Sprintf("%d", val)
	case float64:
		// 'g' format drops trailing ".0" for whole numbers, so float 1.0
		// produces "1" - matching the int representation. Don't change to 'f'.
		return strconv.FormatFloat(val, 'g', -1, 64)
	case bool:
		return fmt.Sprintf("%v", val)
	case *RadError:
		return val.Hash()
	default:
		panic(fmt.Sprintf("Cannot convert %s to Go map key", TypeAsString(v)))
	}
}

func (left RadValue) Equals(right RadValue) bool {
	return left.equals(right, nil)
}

// comparingPairs holds the pairs of lists or maps being compared by the calls
// enclosing this one. Circular data leads back to a pair already under
// comparison; that inner comparison counts as equal, so the result rests on
// everything else the two sides hold and the walk terminates.
type comparingPairs map[[2]any]bool

func (left RadValue) equals(right RadValue, comparing comparingPairs) bool {
	leftT := left.Type()
	rightT := right.Type()

	if leftT != rightT {
		// int/float: compare as float64, with round-trip check for precision
		if leftT == rl.RadIntT && rightT == rl.RadFloatT {
			asFloat := float64(left.Val.(int64))
			return asFloat == right.Val.(float64) && int64(asFloat) == left.Val.(int64)
		}
		if leftT == rl.RadFloatT && rightT == rl.RadIntT {
			asFloat := float64(right.Val.(int64))
			return left.Val.(float64) == asFloat && int64(asFloat) == right.Val.(int64)
		}
		// error/string: compare by plain text
		if leftT == rl.RadErrorT && rightT == rl.RadStrT {
			return left.Val.(*RadError).Msg().Plain() == right.Val.(RadString).Plain()
		}
		if leftT == rl.RadStrT && rightT == rl.RadErrorT {
			return left.Val.(RadString).Plain() == right.Val.(*RadError).Msg().Plain()
		}
		return false
	}

	switch coercedLeft := left.Val.(type) {
	case RadString:
		coercedRight := right.Val.(RadString)
		return coercedLeft.Plain() == coercedRight.Plain()
	case int64, float64, bool:
		return left.Val == right.Val
	case *RadList:
		coercedRight := right.Val.(*RadList)
		return coercedLeft.equals(coercedRight, comparing)
	case *RadMap:
		coercedRight := right.Val.(*RadMap)
		return coercedLeft.equals(coercedRight, comparing)
	case RadNull:
		// we know they're both null, so true
		return true
	case *RadError:
		coercedRight := right.Val.(*RadError)
		return coercedLeft.Equals(coercedRight)
	default:
		return false
	}
}

func (v RadValue) RequireType(i *Interpreter, node rl.Node, errPrefix string, allowedTypes ...rl.RadType) RadValue {
	for _, allowedType := range allowedTypes {
		if v.Type() == allowedType {
			return v
		}
	}

	i.emitErrorf(rl.ErrTypeMismatch, node, "%s: %s", errPrefix, TypeAsString(v))
	panic(UNREACHABLE)
}

func (v RadValue) RequireNotType(
	i *Interpreter,
	node rl.Node,
	errPrefix string,
	disallowedTypes ...rl.RadType,
) RadValue {
	for _, disallowedType := range disallowedTypes {
		if v.Type() == disallowedType {
			i.emitErrorf(rl.ErrTypeMismatch, node, "%s: %s", errPrefix, TypeAsString(v))
			panic(UNREACHABLE)
		}
	}

	return v
}

func (v RadValue) TruthyFalsy() bool {
	if v == VOID_SENTINEL {
		// should we even error?
		return false
	}

	out := false
	NewTypeVisitorUnsafe().ForInt(func(v RadValue, i int64) {
		out = i != 0
	}).ForFloat(func(v RadValue, f float64) {
		out = f != 0
	}).ForString(func(v RadValue, s RadString) {
		out = s.Plain() != ""
	}).ForBool(func(v RadValue, b bool) {
		out = b
	}).ForList(func(v RadValue, l *RadList) {
		out = l.Len() != 0
	}).ForMap(func(v RadValue, m *RadMap) {
		out = m.Len() != 0
	}).ForNull(func(v RadValue, n RadNull) {
		out = false
	}).ForError(func(v RadValue, e *RadError) {
		out = true
	}).Visit(v)
	return out
}

func (v RadValue) Accept(visitor *RadTypeVisitor) {
	switch coerced := v.Val.(type) {
	case bool:
		if visitor.visitBool != nil {
			visitor.visitBool(v, coerced)
			return
		}
	case int64:
		if visitor.visitInt != nil {
			visitor.visitInt(v, coerced)
			return
		}
	case float64:
		if visitor.visitFloat != nil {
			visitor.visitFloat(v, coerced)
			return
		}
	case RadString:
		if visitor.visitString != nil {
			visitor.visitString(v, coerced)
			return
		}
	case *RadList:
		if visitor.visitList != nil {
			visitor.visitList(v, coerced)
			return
		}
	case *RadMap:
		if visitor.visitMap != nil {
			visitor.visitMap(v, coerced)
			return
		}
	case RadFn:
		if visitor.visitFn != nil {
			visitor.visitFn(v, coerced)
			return
		}
	case RadNull:
		if visitor.visitNull != nil {
			visitor.visitNull(v, coerced)
			return
		}
	case *RadError:
		if visitor.visitError != nil {
			visitor.visitError(v, coerced)
			return
		}
	}
	if visitor.defaultVisit != nil {
		visitor.defaultVisit(v)
		return
	}
	visitor.UnhandledTypeError(v)
}

func (v RadValue) ToGoValue() interface{} {
	return v.toGoValue(nil)
}

// goValues maps each list and map already converted to its Go counterpart. A
// list or map met again reuses that counterpart, so circular data converts to
// equally circular Go data instead of recursing forever.
type goValues map[any]interface{}

func (v RadValue) toGoValue(built goValues) (out interface{}) {
	if v == VOID_SENTINEL {
		return nil // or should we return an error?
	}

	NewTypeVisitorUnsafe().
		ForBool(func(val RadValue, actual bool) {
			out = actual
		}).
		ForInt(func(val RadValue, actual int64) {
			out = actual
		}).
		ForFloat(func(val RadValue, actual float64) {
			out = actual
		}).
		ForString(func(val RadValue, actual RadString) {
			out = actual.Plain()
		}).
		ForList(func(val RadValue, actual *RadList) {
			out = actual.toGoList(built)
		}).
		ForMap(func(val RadValue, actual *RadMap) {
			out = actual.toGoMap(built)
		}).
		ForNull(func(val RadValue, actual RadNull) {
			out = nil
		}).
		ForFn(func(val RadValue, actual RadFn) {
			// Use the rl sentinel so a function nested in a collection can be
			// type-checked without rl needing to know about core.RadFn.
			out = rl.FnGoValue{}
		}).
		ForError(func(val RadValue, actual *RadError) {
			out = actual.Msg().String()
		}).Visit(v)
	return
}

func (v RadValue) ToCompatSubject() (out rl.TypingCompatVal) {
	if v == VOID_SENTINEL {
		return rl.NewVoidSubject()
	}

	NewTypeVisitorUnsafe().
		ForBool(func(val RadValue, actual bool) {
			out = rl.NewBoolSubject(actual)
		}).
		ForInt(func(val RadValue, actual int64) {
			out = rl.NewIntSubject(actual)
		}).
		ForFloat(func(val RadValue, actual float64) {
			out = rl.NewFloatSubject(actual)
		}).
		ForString(func(val RadValue, actual RadString) {
			out = rl.NewStrSubject(actual.Plain())
		}).
		ForList(func(val RadValue, actual *RadList) {
			out = rl.NewListSubject()
			out.Val = actual.ToGoList()
		}).
		ForMap(func(val RadValue, actual *RadMap) {
			out = rl.NewMapSubject()
			out.Val = actual.ToGoMap()
		}).
		ForNull(func(val RadValue, actual RadNull) {
			out = rl.NewNullSubject()
		}).
		ForFn(func(val RadValue, actual RadFn) {
			out = rl.NewFnSubject()
		}).
		ForError(func(RadValue, *RadError) {
			out = rl.NewErrorSubject()
		}).Visit(v)
	return
}

func newRadValue(i *Interpreter, node rl.Node, value interface{}) RadValue {
	switch coerced := value.(type) {
	case RadValue:
		return coerced
	case []RadValue: // todo risky to have this? might cover up issues
		list := NewRadList()
		list.Values = coerced
		return newRadValue(i, node, list)
	case RadString:
		return RadValue{Val: coerced}
	case string:
		return RadValue{Val: NewRadString(coerced)}
	case int:
		return RadValue{Val: int64(coerced)}
	case int64, float64, bool:
		return RadValue{Val: coerced}
	case *RadList:
		return RadValue{Val: coerced}
	case RadList:
		return RadValue{Val: &coerced}
	case *RadMap:
		return RadValue{Val: coerced}
	case RadMap:
		return RadValue{Val: &coerced}
	case RadFn:
		return RadValue{Val: coerced}
	case *RadError:
		return RadValue{Val: coerced}
	case map[string]interface{}:
		radMap := NewRadMap()
		for key, val := range coerced {
			radMap.Set(newRadValue(i, node, key), newRadValue(i, node, val))
		}
		return RadValue{Val: radMap}
	case []interface{}:
		list := NewRadListFromGeneric(i, node, coerced)
		return RadValue{Val: list}
	case []string:
		list := NewRadListFromGeneric(i, node, coerced)
		return RadValue{Val: list}
	case RadNull, nil:
		return RadValue{Val: RAD_NULL}
	default:
		if i != nil && node != nil {
			i.emitErrorf(rl.ErrTypeMismatch, node, "Unsupported value type: %s", TypeAsString(coerced))
			panic(UNREACHABLE)
		} else {
			panic(fmt.Sprintf("Bug! Unsafe call w/ unsupported value type: %T", coerced))
		}
	}
}

func newRadValues(i *Interpreter, node rl.Node, value ...interface{}) RadValue {
	if len(value) == 0 {
		return RAD_NULL_VAL
	}

	if len(value) == 1 {
		val := value[0]
		err, ok := val.(*RadError)
		if ok && err.Span == nil {
			err.SetSpan(nodeSpanPtr(node))
		}
		return newRadValue(i, node, val)
	}

	list := NewRadList()
	for _, v := range value {
		list.Append(newRadValue(i, node, v))
	}
	return newRadValue(i, node, list)
}

func newRadValueStr(str string) RadValue {
	return newRadValue(nil, nil, str)
}

func newRadValueRadStr(str RadString) RadValue {
	return newRadValue(nil, nil, str)
}

func newRadValueInt(val int) RadValue {
	return newRadValue(nil, nil, val)
}

func newRadValueInt64(val int64) RadValue {
	return newRadValue(nil, nil, val)
}

func newRadValueFloat64(val float64) RadValue {
	return newRadValue(nil, nil, val)
}

func newRadValueBool(val bool) RadValue {
	return newRadValue(nil, nil, val)
}

func newRadValueMap(val *RadMap) RadValue {
	return newRadValue(nil, nil, val)
}

func newRadValueList(val *RadList) RadValue {
	return newRadValue(nil, nil, val)
}

func newRadValueFn(val RadFn) RadValue {
	return newRadValue(nil, nil, val)
}

func newRadValueError(val *RadError) RadValue {
	return newRadValue(nil, nil, val)
}
