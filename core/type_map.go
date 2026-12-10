package core

import (
	"fmt"
	"strings"

	"github.com/amterp/rad/rts/rl"

	"github.com/samber/lo"
)

// RadMap does not carry declared key/value types. Type enforcement happens
// only at function call boundaries via TypingT.IsCompatibleWith - mutations
// like Set are unchecked. See docs/type_system.md.
type RadMap struct {
	// keys are hashes of a RadValue
	// cannot be collections, though (no maps, lists)
	mapping map[string]RadValue
	keys    []RadValue
}

func NewRadMap() *RadMap {
	return &RadMap{
		mapping: make(map[string]RadValue),
		keys:    []RadValue{},
	}
}

// ShallowCopy creates a shallow copy of the map (keys and values are not deep copied)
func (m *RadMap) ShallowCopy() *RadMap {
	newMap := NewRadMap()
	for _, key := range m.keys {
		value, _ := m.Get(key)
		newMap.Set(key, value)
	}
	return newMap
}

func (m *RadMap) Set(key RadValue, value RadValue) {
	if value == VOID_SENTINEL {
		m.Delete(key)
		return
	}

	if _, exists := m.mapping[key.Hash()]; !exists {
		m.keys = append(m.keys, key)
	}
	m.mapping[key.Hash()] = value
}

func (m *RadMap) SetPrimitiveStr(key string, value string) {
	m.Set(newRadValueStr(key), newRadValueStr(value))
}

func (m *RadMap) SetPrimitiveInt(key string, value int) {
	m.Set(newRadValueStr(key), newRadValueInt(value))
}

func (m *RadMap) SetPrimitiveInt64(key string, value int64) {
	m.Set(newRadValueStr(key), newRadValueInt64(value))
}

func (m *RadMap) SetPrimitiveFloat(key string, value float64) {
	m.Set(newRadValueStr(key), newRadValueFloat64(value))
}

func (m *RadMap) SetPrimitiveBool(key string, value bool) {
	m.Set(newRadValueStr(key), newRadValueBool(value))
}

func (m *RadMap) SetPrimitiveMap(key string, value *RadMap) {
	m.Set(newRadValueStr(key), newRadValueMap(value))
}

func (m *RadMap) SetPrimitiveList(key string, value *RadList) {
	m.Set(newRadValueStr(key), newRadValueList(value))
}

func (m *RadMap) Get(key RadValue) (RadValue, bool) {
	val, exists := m.mapping[key.Hash()]
	return val, exists
}

func (m *RadMap) GetByKey(i *Interpreter, node rl.Node, key RadValue) RadValue {
	value, ok := m.Get(key)
	if !ok {
		errVal := newRadValue(i, node, NewErrorStrf("Key not found: %s", ToPrintable(key)).SetCode(rl.ErrKeyNotFound))
		i.NewRadPanic(node, errVal).Panic()
	}
	return value
}

// Keys returns a copy, so a caller can delete from the map while ranging over
// the result: Delete shifts the internal key slice in place.
func (m *RadMap) Keys() []RadValue {
	keys := make([]RadValue, len(m.keys))
	copy(keys, m.keys)
	return keys
}

func (m *RadMap) Values() []RadValue {
	var values []RadValue
	for _, key := range m.keys {
		values = append(values, m.mapping[key.Hash()])
	}
	return values
}

func (m *RadMap) ContainsKey(key RadValue) bool {
	_, exists := m.mapping[key.Hash()]
	return exists
}

func (m *RadMap) Len() int64 {
	return int64(len(m.mapping))
}

func (m *RadMap) Delete(key RadValue) {
	delete(m.mapping, key.Hash())
	// O(n) a little sad but probably okay
	for i, k := range m.keys {
		if k.Equals(key) {
			m.keys = append(m.keys[:i], m.keys[i+1:]...)
			break
		}
	}
}

// fn should return false when it wants to stop. True to continue. Range visits
// the keys present when it starts, skipping any that fn deletes before their turn.
func (m *RadMap) Range(fn func(key, value RadValue) bool) {
	for _, key := range m.Keys() {
		val, exists := m.mapping[key.Hash()]
		if !exists {
			continue
		}
		if !fn(key, val) {
			return
		}
	}
}

func (m *RadMap) ToString() string {
	return m.toString(nil)
}

func (m *RadMap) toString(path containerPath) string {
	if m.Len() == 0 {
		return "{ }"
	}
	if path[m] {
		return "{...}"
	}
	if path == nil {
		path = containerPath{}
	}
	path[m] = true
	defer delete(path, m)

	var sb strings.Builder
	sb.WriteString("{ ")

	for i, key := range m.keys {
		value := m.mapping[key.Hash()]
		sb.WriteString(fmt.Sprintf(`%s: %s`, toPrintable(key, true, path), toPrintable(value, true, path)))

		if i < len(m.keys)-1 {
			sb.WriteString(", ")
		}
	}

	sb.WriteString(" }")
	return sb.String()
}

func (l *RadMap) Equals(right *RadMap) bool {
	return l.equals(right, nil)
}

func (l *RadMap) equals(right *RadMap, comparing comparingPairs) bool {
	if l.Len() != right.Len() {
		return false
	}
	pair := [2]any{l, right}
	if comparing[pair] {
		return true
	}
	if comparing == nil {
		comparing = comparingPairs{}
	}
	comparing[pair] = true
	defer delete(comparing, pair)

	for _, key := range l.Keys() {
		if val, exists := right.Get(key); !exists {
			return false
		} else if !l.mapping[key.Hash()].equals(val, comparing) {
			return false
		}
	}

	return true
}

func (m *RadMap) AsErrMsg(i *Interpreter, node rl.Node) string {
	codeKey := newRadValueStr(constCode)
	msgKey := newRadValueStr(constMsg)
	if m.ContainsKey(codeKey) && m.ContainsKey(msgKey) {
		code, _ := m.Get(codeKey)
		msg, _ := m.Get(msgKey)
		return fmt.Sprintf("%s (error %s)", msg.Val, code.Val)
	}

	keyStrs := lo.Map(m.Keys(), func(k RadValue, _ int) string { return ToPrintableQuoteStr(k.Val, false) })
	i.emitErrorf(rl.ErrInternalBug, node, "Bug: Map is not an error message, contains keys: %s", keyStrs)
	panic(UNREACHABLE)
}

func (m *RadMap) ToGoMap() map[string]interface{} {
	return m.toGoMap(nil)
}

func (m *RadMap) toGoMap(built goValues) map[string]interface{} {
	if goMap, ok := built[m]; ok {
		return goMap.(map[string]interface{})
	}
	if built == nil {
		built = goValues{}
	}
	goMap := make(map[string]interface{}, len(m.mapping))
	built[m] = goMap
	for _, key := range m.keys {
		goMap[key.GoMapKey()] = m.mapping[key.Hash()].toGoValue(built)
	}
	return goMap
}
