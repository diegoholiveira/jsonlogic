package jsonlogic

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/diegoholiveira/jsonlogic/v3/internal/javascript"
)

// literal wraps a value bound from data by bindVars; evaluating it returns the
// value unchanged.
type literal struct {
	value any
}

// solveVars substitutes resolved vars into the rule for display. Use bindVars
// for logic that will be evaluated.
func solveVars(values, data any) any {
	return resolveVars(values, data, false)
}

// bindVars substitutes outer-scope vars into logic that will be evaluated
// against another scope, wrapping non-primitive values in literal.
func bindVars(values, data any) any {
	return resolveVars(values, data, true)
}

func resolveVars(values, data any, bind bool) any {
	if m, ok := values.(map[string]any); ok {
		if len(m) == 0 {
			return m
		}
		// apply treats multi-key maps as values.
		if bind && len(m) > 1 {
			return m
		}
		logic := map[string]any{}

		for key, value := range m {
			if key == "var" {
				if readsItem(value) {
					logic["var"] = value
					continue
				}

				var val any
				if bind {
					val = lookupOuterVar(parseValues(value, data), data)
				} else {
					val = getVar(value, data)
				}
				if val != nil {
					if bind && !isPrimitive(val) {
						return literal{value: val}
					}
					return val
				}

				logic["var"] = value
			} else {
				logic[key] = resolveVars(value, data, bind)
			}
		}

		return any(logic)
	}

	if s, ok := values.([]any); ok {
		if len(s) == 0 {
			return s
		}
		logic := make([]any, 0, len(s))

		for _, value := range s {
			logic = append(logic, resolveVars(value, data, bind))
		}

		return logic
	}

	return values
}

// readsItem reports whether the arguments of a var in the rule always read the item that is
// being evaluated, instead of the outer data: the path is empty or starts with a dot.
func readsItem(values any) bool {
	if list, ok := values.([]any); ok {
		if len(list) == 0 {
			return true
		}
		values = list[0]
	}
	s, ok := values.(string)
	return values == nil || (ok && (s == "" || strings.HasPrefix(s, ".")))
}

// lookupOuterVar resolves the evaluated arguments of a var against the outer data. It gives
// nil when the var is not there: the item may have it, so it is too soon for the default.
func lookupOuterVar(values, data any) any {
	path := values
	if list, ok := values.([]any); ok && len(list) > 0 {
		path = list[0]
	}
	if path == nil || !isKeyOf(data, path) {
		return nil
	}
	return lookupVar([]any{path}, data)
}

// isKeyOf reports whether a condition may read a path from the outer data. The length of an
// outer list and the characters of an outer string are not keys that someone wrote there.
func isKeyOf(data, path any) bool {
	switch data.(type) {
	case string:
		return false
	case []any:
		return path != "length"
	}
	return true
}

func getVar(values, data any) any {
	return lookupVar(parseValues(values, data), data)
}

// lookupVar resolves an already-evaluated var path against data.
func lookupVar(values, data any) any {
	path := values

	var _default any

	if v, ok := values.([]any); ok { // syntax sugar
		path = nil
		if len(v) > 0 {
			path = v[0]
		}
		if len(v) > 1 {
			_default = v[1]
		}
	}

	if path == nil || path == "" {
		return data
	}

	if data == nil {
		return _default
	}

	rest := javascript.ToString(path)

	_value := data

	for more := true; more; {
		var part string
		part, rest, more = strings.Cut(rest, ".")
		if part == "" {
			continue
		}

		var found bool
		if _value, found = property(_value, part); !found {
			return _default
		}
	}

	return _value
}

// property returns the property of a value with the given name, like value[name] in
// JavaScript. The characters of a string are Unicode code points, as in substr.
func property(value any, name string) (result any, found bool) {
	switch v := value.(type) {
	case map[string]any:
		result, found = v[name]
		return result, found
	case []any:
		if name == "length" {
			return float64(len(v)), true
		}
		if i, ok := parseIndex(name, len(v)); ok {
			return v[i], true
		}
	case string:
		characters := []rune(v)
		if name == "length" {
			return float64(len(characters)), true
		}
		if i, ok := parseIndex(name, len(characters)); ok {
			return string(characters[i]), true
		}
	}
	return nil, false
}

// parseIndex returns the position that a property name selects. "01" is not one.
func parseIndex(name string, length int) (int, bool) {
	i, err := strconv.Atoi(name)
	return i, err == nil && i >= 0 && i < length && strconv.Itoa(i) == name
}

func solveVarsBackToJsonLogic(rule, data any) (json.RawMessage, error) {
	ruleMap, ok := rule.(map[string]any)
	if !ok {
		return marshalUnescaped(solveVars(rule, data))
	}
	result := make(map[string]any)

	for operator, values := range ruleMap {
		result[operator] = solveVars(values, data)
	}

	return marshalUnescaped(result)
}

func marshalUnescaped(result any) (json.RawMessage, error) {
	resultJson, err := json.Marshal(result)
	if err != nil {
		return nil, err
	}

	// we need to use Unquote due to unicode characters (example \u003e= need to be >=)
	// used for prettier json.RawMessage
	resultEscaped, err := strconv.Unquote(strings.ReplaceAll(strconv.Quote(string(resultJson)), `\\u`, `\u`))
	if err != nil {
		return nil, err
	}

	return []byte(resultEscaped), nil
}

// deepCopyMap returns a recursively deep-copied map[string]any.
func deepCopyMap(v map[string]any) map[string]any {
	out := make(map[string]any, len(v))
	for k, v2 := range v {
		out[k] = deepCopyAny(v2)
	}
	return out
}

// deepCopyAny is the recursive helper for deepCopyMap.
// It handles map[string]any, []any, and primitive values, the only types produced by encoding/json.
func deepCopyAny(v any) any {
	switch val := v.(type) {
	case map[string]any:
		return deepCopyMap(val)
	case []any:
		out := make([]any, len(val))
		for i, v2 := range val {
			out[i] = deepCopyAny(v2)
		}
		return out
	default:
		return val
	}
}

func setProperty(values, data any) any {
	parsed, ok := parseValues(values, data).([]any)
	if !ok {
		return nil
	}

	if len(parsed) < 3 {
		if len(parsed) == 0 {
			return nil
		}
		return parsed[0]
	}

	object, ok := parsed[0].(map[string]any)
	if !ok {
		return parsed[0]
	}

	property, ok := parsed[1].(string)
	if !ok {
		return parsed[0]
	}

	checkNesting(object, 0)
	modified := deepCopyMap(object)
	modified[property] = parsed[2]

	return modified
}
