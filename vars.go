package jsonlogic

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/diegoholiveira/jsonlogic/v3/internal/javascript"
)

// scopedVar is a var in the condition of filter, all, some or none. It reads the item and,
// when the item does not have it, each of the scopes around the item.
type scopedVar struct {
	values any
	// scopes holds the data around the item, from the innermost to the outermost.
	scopes []any
}

// evaluated holds the arguments of an operator that were already evaluated, so that
// parseValues does not evaluate them again.
type evaluated struct {
	values any
}

func (v scopedVar) eval(item any) any {
	values := parseValues(v.values, item)
	path := values
	if list, ok := path.([]any); ok {
		path = nil
		if len(list) > 0 {
			path = list[0]
		}
	}

	if _, found := lookupPath(path, item); !found {
		for _, scope := range v.scopes {
			if value, found := lookupPath(path, scope); found && isKeyOf(scope, path) {
				return value
			}
		}
	}

	// The operator gives the value of the item or the default one. It may have been replaced
	// with AddOperator.
	return operation("var", evaluated{values}, item)
}

// bindVars makes the vars of a condition fall back to data when the item does not have them.
// Inside the condition of another filter, all, some or none, data is the item around.
func bindVars(values, data any) any {
	switch v := values.(type) {
	case scopedVar:
		return scopedVar{values: bindVars(v.values, data), scopes: append([]any{data}, v.scopes...)}
	case []any:
		bound := make([]any, len(v))
		for i, item := range v {
			bound[i] = bindVars(item, data)
		}
		return bound
	case map[string]any:
		for operator, arguments := range v {
			// apply treats maps with many keys as values, and so are the ones without an operator.
			if len(v) > 1 || !isOperator(operator) || (operator == "var" && readsItem(arguments)) {
				return v
			}
			bound := bindVars(arguments, data)
			if operator == "var" {
				return scopedVar{values: bound, scopes: []any{data}}
			}
			return map[string]any{operator: bound}
		}
	}
	return values
}

// solveVars substitutes resolved vars into the rule for display. Use bindVars
// for logic that will be evaluated.
func solveVars(values, data any) any {
	if m, ok := values.(map[string]any); ok {
		if len(m) == 0 {
			return m
		}
		logic := map[string]any{}

		for key, value := range m {
			if key == "var" {
				if readsItem(value) {
					logic["var"] = value
					continue
				}

				val := getVar(value, data)
				if val != nil {
					return val
				}

				logic["var"] = value
			} else {
				logic[key] = solveArguments(key, value, data)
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
			logic = append(logic, solveVars(value, data))
		}

		return logic
	}

	return values
}

// solveArguments is solveVars for the arguments of an operator.
func solveArguments(operator string, arguments, data any) any {
	args, ok := arguments.([]any)
	if !ok || len(args) < 2 {
		return solveVars(arguments, data)
	}

	switch operator {
	case "filter", "map", "reduce", "all", "some", "none":
		solved := make([]any, len(args))
		for i, arg := range args {
			switch {
			case i != 1:
				solved[i] = solveVars(arg, data)
			case operator == "map" || operator == "reduce":
				solved[i] = arg // its vars never read the outer data
			default:
				solved[i] = solveCondition(arg, solved[0], data)
			}
		}
		return solved
	}
	return solveVars(arguments, data)
}

// solveCondition substitutes the vars of a condition that read the outer data for every item.
// The other ones stay as they are, because their value depends on the item.
func solveCondition(values, subject, data any) any {
	items, ok := subject.([]any)
	if !ok {
		return values // the items are not known without evaluating the rule
	}

	switch v := values.(type) {
	case []any:
		solved := make([]any, len(v))
		for i, value := range v {
			solved[i] = solveCondition(value, subject, data)
		}
		return solved
	case map[string]any:
		for operator, arguments := range v {
			if len(v) > 1 || !isOperator(operator) {
				return v
			}
			switch operator {
			case "var":
				return solveConditionVar(v, items, data)
			case "filter", "map", "reduce", "all", "some", "none":
				return v // its vars also read the items of another list
			}
			return map[string]any{operator: solveCondition(arguments, subject, data)}
		}
	}
	return values
}

// solveConditionVar returns the outer value of a var, or the var itself when it may read an item.
func solveConditionVar(rule map[string]any, items []any, data any) any {
	path := rule["var"]
	if readsItem(path) {
		return rule
	}
	if list, ok := path.([]any); ok {
		path = list[0]
	}
	if isContainer(path) {
		return rule
	}

	for _, item := range items {
		if m, ok := item.(map[string]any); ok && len(m) == 1 {
			for key := range m {
				if isOperator(key) {
					return rule // a rule in a literal list
				}
			}
		}
		if _, found := lookupPath(path, item); found {
			return rule
		}
	}

	if value, _ := lookupPath(path, data); value != nil && isKeyOf(data, path) {
		return value
	}
	return rule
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

	if value, found := lookupPath(path, data); found {
		return value
	}
	return _default
}

// lookupPath resolves a path, which may be of any type, against data.
func lookupPath(path, data any) (value any, found bool) {
	if path == nil || path == "" {
		return data, true
	}

	rest := javascript.ToString(path)

	value = data

	for more := true; more; {
		var part string
		part, rest, more = strings.Cut(rest, ".")
		if part == "" {
			continue
		}

		if value, found = property(value, part); !found {
			return nil, false
		}
	}

	return value, data != nil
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
		result[operator] = solveArguments(operator, values, data)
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
