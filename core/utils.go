package core

import (
	"encoding/json"
	"fmt"
	"runtime/debug"
	"strconv"
	"strings"

	com "github.com/amterp/rad/core/common"

	"github.com/amterp/rad/rts/rl"
)

func ToPrintable(val interface{}) string {
	return ToPrintableQuoteStr(val, true)
}

func ToPrintableQuoteStr(val interface{}, quoteStrings bool) string {
	return toPrintable(val, quoteStrings, nil)
}

// containerPath holds the lists and maps that the calls enclosing this one are
// walking. Meeting one of them again means the data is circular: printing shows
// a marker there, and JSON conversion stops with an error. Only the current path
// counts, so a list that merely appears twice, as in [a, a], is walked in full
// both times.
type containerPath map[any]bool

func toPrintable(val interface{}, quoteStrings bool, path containerPath) string {
	switch coerced := val.(type) {
	case int64:
		return strconv.FormatInt(coerced, 10)
	case float64:
		// todo results many cases of printing many places due to float imprecision. Display fewer places?
		return strconv.FormatFloat(coerced, 'f', -1, 64)
	case string:
		// todo based on contents, should escape quotes, or use other quotes. python does this.
		if quoteStrings {
			return `"` + coerced + `"`
		} else {
			return coerced
		}
	case RadString:
		return toPrintable(coerced.String(), quoteStrings, path)
	case RadValue:
		return toPrintable(coerced.Val, quoteStrings, path)
	case bool:
		return strconv.FormatBool(coerced)
	case *[]interface{}:
		return toPrintable(*coerced, quoteStrings, path)
	case []interface{}:
		out := "["
		for i, elem := range coerced {
			if i > 0 {
				out += ", "
			}
			out += toPrintable(elem, quoteStrings, path)
		}
		return out + "]"
	case *RadList:
		return coerced.toString(path)
	case RadList:
		return coerced.toString(path)
	case *RadMap:
		return coerced.toString(path)
	case RadMap:
		return coerced.toString(path)
	case RadFn:
		return coerced.ToString()
	case RadNull:
		return "null"
	case *RadError:
		return toPrintable(coerced.Msg().String(), quoteStrings, path)
	case nil:
		return "null"
	default:
		RP.RadErrorExit(fmt.Sprintf("Bug! Unhandled type for printable: %T", val))
		panic(UNREACHABLE)
	}
}

func TypeAsString(val interface{}) string {
	switch coerced := val.(type) {
	case RadValue:
		return TypeAsString(coerced.Val)
	case int64:
		return "int"
	case float64:
		return "float"
	case json.Number:
		if num, ok := jsonNumberToNative(coerced); ok {
			return TypeAsString(num)
		}
		return "float"
	case RadString, string:
		return rl.T_STR
	case bool:
		return "bool"
	case []interface{}, *[]interface{}, RadList, *RadList:
		return "list"
	case RadMap, *RadMap, map[string]interface{}:
		return "map"
	case RadFn:
		return "function"
	case RadNull:
		return "null"
	case nil:
		return "null"
	case *RadError:
		return "error"
	default:
		RP.RadErrorExit(fmt.Sprintf("Bug! Unhandled type for TypeAsString: %T\n%s\n", val, debug.Stack()))
		panic(UNREACHABLE)
	}
}

// jsonNumberToNative turns a number decoded with UseNumber into an int64 when it is
// a whole number that fits, else a float64. Going through float64 first would round
// ints above 2^53. Returns false only for text that isn't a number at all.
func jsonNumberToNative(n json.Number) (interface{}, bool) {
	if !strings.ContainsAny(string(n), ".eE") {
		if iVal, err := n.Int64(); err == nil {
			return iVal, true
		}
	}
	if fVal, err := n.Float64(); err == nil {
		return fVal, true
	}
	return nil, false
}

// Convert a json interface{} into native Rad types
func TryConvertJsonToNativeTypes(i *Interpreter, node rl.Node, maybeJsonStr string) (RadValue, error) {
	var m interface{}
	decoder := json.NewDecoder(strings.NewReader(maybeJsonStr))
	decoder.UseNumber()
	err := decoder.Decode(&m)
	if err != nil {
		return newRadValue(i, node, maybeJsonStr), err
	}
	return ConvertToNativeTypes(i, node, m), nil
}

// it was originally implemented because we might capture JSON as a list of unhandled types, but
// now we should be able to capture json and convert it entirely to native Rad types up front
func ConvertToNativeTypes(i *Interpreter, node rl.Node, val interface{}) RadValue {
	switch coerced := val.(type) {
	// strictly speaking, ints are unnecessary as Go unmarshalls them either as float64 or json.Number
	case RadString, string, int64, float64, bool:
		return newRadValue(i, node, coerced)
	case json.Number:
		if num, ok := jsonNumberToNative(coerced); ok {
			return newRadValue(i, node, num)
		}
		i.emitErrorf(rl.ErrParseFloatFailed, node, "Invalid number: %v", string(coerced))
		panic("UNREACHABLE")
	case []interface{}:
		list := NewRadList()
		for _, val := range coerced {
			list.Append(ConvertToNativeTypes(i, node, val))
		}
		return newRadValue(i, node, list)
	case map[string]interface{}:
		m := NewRadMap()
		sortedKeys := com.SortedKeys(coerced)
		for _, key := range sortedKeys {
			m.Set(newRadValue(i, node, key), ConvertToNativeTypes(i, node, coerced[key]))
		}
		return newRadValue(i, node, m)
	case nil:
		return newRadValue(i, node, nil)
	default:
		i.emitErrorf(rl.ErrInternalBug, node, "Unhandled type in array: %T", val)
		panic(UNREACHABLE)
	}
}

func ConvertValuesToNativeTypes(i *Interpreter, node rl.Node, vals []interface{}) []RadValue {
	output := make([]RadValue, len(vals))
	for idx, val := range vals {
		output[idx] = ConvertToNativeTypes(i, node, val)
	}
	return output
}

// converts a Rad data structure to a JSON-schema-adhering structure.
// RadToJsonType stops with an error on circular data, which JSON cannot express.
func RadToJsonType(i *Interpreter, node rl.Node, arg RadValue) interface{} {
	return radToJson(i, node, arg, containerPath{})
}

func radToJson(i *Interpreter, node rl.Node, arg RadValue, path containerPath) interface{} {
	switch coerced := arg.Val.(type) {
	case RadString:
		return coerced.Plain()
	case int64, float64, bool:
		return coerced
	case *RadList:
		exitIfCircular(i, node, path, coerced)
		defer delete(path, coerced)
		slice := make([]interface{}, 0)
		for _, elem := range coerced.Values {
			slice = append(slice, radToJson(i, node, elem, path))
		}
		return slice
	case *RadMap:
		exitIfCircular(i, node, path, coerced)
		defer delete(path, coerced)
		mapping := make(map[string]interface{})
		for _, key := range coerced.Keys() {
			value, _ := coerced.Get(key)
			mapping[ToPrintableQuoteStr(key, false)] = radToJson(i, node, value, path)
		}
		return mapping
	case RadNull:
		return nil
	case *RadError:
		return coerced.Msg().Plain()
	default:
		RP.RadErrorExit(fmt.Sprintf("Bug! Unhandled type for RadToJsonType: %T\n%s\n", arg.Val, debug.Stack()))
		panic(UNREACHABLE)
	}
}

func JsonToString(jsonVal interface{}) string {
	jsonBytes, err := json.Marshal(jsonVal)
	if err != nil {
		fmt.Println("Error marshaling JSON:", err)
		RP.RadErrorExit(
			fmt.Sprintf("Bug! Non-marshallable json object passed to JsonToString (%T): %v", jsonVal, jsonVal),
		)
	}

	return string(jsonBytes)
}

func AbsInt(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

func AbsFloat(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

// exitIfCircular adds container to path, first stopping with an error if it is
// already there: the data refers back to a list or map that contains it.
func exitIfCircular(i *Interpreter, node rl.Node, path containerPath, container any) {
	if path[container] {
		i.emitErrorf(rl.ErrCircularData, node, "Cannot convert circular data to JSON")
	}
	path[container] = true
}
