package jsonlogic

import (
	"fmt"
	"strings"

	"github.com/diegoholiveira/jsonlogic/v3/internal/javascript"
)

// ErrReduceDataType represents an error when an unsupported data type is used in reduce operations.
// It contains the data type name that caused the error.
type ErrReduceDataType struct {
	dataType string
}

func (e ErrReduceDataType) Error() string {
	return fmt.Sprintf("The type \"%s\" is not supported", e.dataType)
}

// extractSubject returns the list that an operator iterates over. ok is false when its
// first argument is missing or gives any other value.
func extractSubject(args []any, data any) (list []any, ok bool) {
	if len(args) == 0 {
		return nil, false
	}
	if list, ok := args[0].([]any); ok {
		if allPrimitive(list) {
			return list, true
		}
		return evaluateList(list, data), true
	}
	list, ok = parseValues(args[0], data).([]any)
	return list, ok
}

// condition returns the logic that filter, all, some and none apply to each item. Without
// one, no item passes.
func condition(args []any, data any) any {
	if len(args) < 2 {
		return nil
	}
	return bindVars(args[1], data)
}

// evaluateList evaluates the items of a list of the rule. An object whose only key is not an
// operator is data, so that a rule may iterate over objects with one key.
func evaluateList(list []any, data any) []any {
	evaluated := make([]any, len(list))
	for i, item := range list {
		evaluated[i] = evaluateItem(item, data)
	}
	return evaluated
}

func evaluateItem(item, data any) any {
	switch v := item.(type) {
	case []any:
		return evaluateList(v, data)
	case map[string]any:
		for key := range v {
			if len(v) == 1 && !isOperator(key) {
				return deepCopyMap(v)
			}
		}
	}
	return parseValues(item, data)
}

func filter(values, data any) any {
	args := arguments(values)
	subject, _ := extractSubject(args, data)

	// Pre-allocate result with capacity that's reasonable for filtering
	// Assuming at least half might pass the filter (heuristic)
	result := make([]any, 0, len(subject)/2)

	logic := condition(args, data)

	for _, value := range subject {
		v := parseValues(logic, value)

		if javascript.IsTrue(v) {
			result = append(result, value)
		}
	}

	return result
}

func _map(values, data any) any {
	args := arguments(values)
	subject, _ := extractSubject(args, data)

	result := make([]any, 0, len(subject))

	var logic any
	if len(args) > 1 {
		logic = args[1]
	}

	for _, value := range subject {
		v := parseValues(logic, value)
		result = append(result, v)
	}

	return result
}

func reduce(values, data any) any {
	parsed := values.([]any)
	if len(parsed) < 3 {
		return float64(0)
	}

	var (
		accumulator any
		valueType   string
	)

	{
		initialValue := parseValues(parsed[2], data)

		switch v := initialValue.(type) {
		case bool:
			accumulator = javascript.IsTrue(v)
			valueType = "bool"
		case float64:
			accumulator = v
			valueType = "number"
		case string:
			accumulator = v
			valueType = "string"
		default:
			panic(ErrReduceDataType{
				dataType: fmt.Sprintf("%T", unwrapLiteral(parsed[2])),
			})
		}
	}

	context := map[string]any{
		"current":     float64(0),
		"accumulator": accumulator,
		"valueType":   valueType,
	}

	subject, ok := extractSubject(parsed, data)
	if !ok {
		return float64(0)
	}

	for _, value := range subject {
		if value == nil {
			continue
		}

		context["current"] = value

		v := apply(parsed[1], context)

		switch context["valueType"] {
		case "bool":
			context["accumulator"] = javascript.IsTrue(v)
		case "number":
			context["accumulator"] = toNumber(v)
		case "string":
			context["accumulator"] = toString(v)
		}
	}

	return context["accumulator"]
}

// parseInOperands evaluates the operands of "in". A list of primitives evaluates to
// itself, so it is used as is instead of being copied. b may be a *stringSet.
func parseInOperands(values, data any) (a, b any) {
	if pair, ok := values.([]any); ok && len(pair) == 2 {
		a = parseValues(pair[0], data)
		switch list := pair[1].(type) {
		case *stringSet:
			return a, list
		case []any:
			if allPrimitive(list) {
				return a, pair[1]
			}
		}
		return a, parseValues(pair[1], data)
	}

	parsed := operands(values, data)
	return javascript.At(parsed, 0), javascript.At(parsed, 1)
}

func allPrimitive(list []any) bool {
	for _, item := range list {
		if item != nil && !isPrimitive(item) {
			return false
		}
	}
	return true
}

func _in(values, data any) any {
	a, b := parseInOperands(values, data)

	if set, ok := b.(*stringSet); ok {
		if s, ok := a.(string); ok {
			return set.contains(s)
		}
		b = set.list
	}

	if bs, ok := b.(string); ok {
		return strings.Contains(bs, javascript.ToString(a))
	}

	bSlice, ok := b.([]any)
	if !ok {
		return false
	}

	for _, element := range bSlice {
		// Not in json-logic-js: a list of two items is a range.
		if es, ok := element.([]any); ok && len(es) == 2 && !isContainer(a) {
			if _inRange(a, es) {
				return true
			}

			continue
		}

		if strictEquals(a, element) {
			return true
		}
	}

	return false
}

func merge(values, data any) any {
	inputSlice := operands(values, data)
	sliceLen := len(inputSlice)
	if sliceLen == 0 {
		return inputSlice
	}

	totalCapacity := 0
	for _, value := range inputSlice {
		if sv, ok := value.([]any); ok {
			totalCapacity += len(sv)
		} else {
			totalCapacity++
		}
	}

	result := make([]any, 0, totalCapacity)

	for _, value := range inputSlice {
		sv, ok := value.([]any)
		if !ok {
			result = append(result, value)
			continue
		}

		result = append(result, sv...)
	}

	return result
}

func missing(values, data any) any {
	values = parseValues(values, data)
	if _, ok := values.(string); ok {
		values = []any{values}
	}

	s := values.([]any)
	if len(s) == 0 {
		return []any{}
	}

	missing := make([]any, 0, len(s))

	for _, _var := range s {
		if isMissing(lookupVar(_var, data)) {
			missing = append(missing, _var)
		}
	}

	return missing
}

// isMissing reports whether a value counts as missing: like json-logic-js,
// both null and the empty string do.
func isMissing(value any) bool {
	return value == nil || value == ""
}

func missingSome(values, data any) any {
	parsed := parseValues(values, data).([]any)
	number := int(toNumber(parsed[0]))

	vars, ok := parsed[1].([]any)
	if !ok || len(vars) == 0 {
		return []any{}
	}

	missing := make([]any, 0, len(vars))
	foundCount := 0

	for _, _var := range vars {
		if isMissing(lookupVar(_var, data)) {
			missing = append(missing, _var)
		} else {
			foundCount++
		}
	}

	if number > foundCount {
		return missing
	}

	return []any{}
}

func all(values, data any) any {
	args := arguments(values)

	subject, _ := extractSubject(args, data)
	if len(subject) == 0 {
		return false
	}

	logic := condition(args, data)

	for _, value := range subject {
		v := parseValues(logic, value)

		if !javascript.IsTrue(v) {
			return false
		}
	}

	return true
}

func none(values, data any) any {
	return !some(values, data).(bool)
}

func some(values, data any) any {
	args := arguments(values)

	subject, _ := extractSubject(args, data)
	if len(subject) == 0 {
		return false
	}

	logic := condition(args, data)

	for _, value := range subject {
		v := parseValues(logic, value)

		if javascript.IsTrue(v) {
			return true
		}
	}

	return false
}

func _inRange(value any, values []any) bool {
	i := values[0]
	j := values[1]
	v := toNumber(value)

	return v >= toNumber(i) && toNumber(j) >= v
}
