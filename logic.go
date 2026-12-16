package jsonlogic

import (
	"github.com/diegoholiveira/jsonlogic/v3/internal/javascript"
)

// arguments returns the arguments of an operator that evaluates them itself. A value that
// is not a list is the only argument.
func arguments(values any) []any {
	if list, ok := values.([]any); ok {
		return list
	}
	return []any{values}
}

func _and(values, data any) any {
	s := arguments(values)
	if len(s) == 0 {
		return nil
	}
	var last any
	for _, value := range s {
		last = parseValues(value, data)
		if !javascript.IsTrue(last) {
			return last
		}
	}
	return last
}

func _or(values, data any) any {
	s := arguments(values)
	if len(s) == 0 {
		return nil
	}
	var last any
	for _, value := range s {
		last = parseValues(value, data)
		if javascript.IsTrue(last) {
			return last
		}
	}
	return last
}

// conditional implements "if" and "?:". Only the selected clause is
// evaluated, and only once.
func conditional(values, data any) any {
	clauses := arguments(values)

	length := len(clauses)

	if length == 0 {
		return nil
	}

	// Evaluate each if/then pair
	for i := 0; i < length-1; i = i + 2 {
		condition := parseValues(clauses[i], data)

		// If the condition is true, evaluate and return the then clause
		if javascript.IsTrue(condition) {
			return parseValues(clauses[i+1], data)
		}
	}

	// If no matches and there is an odd number of clauses, evaluate and return the else clause
	if length%2 == 1 {
		return parseValues(clauses[length-1], data)
	}

	return nil
}

func negative(values, data any) any {
	// Only a list in the rule is a list of operands: one that a rule gives is the operand.
	if list, ok := values.([]any); ok {
		operand := javascript.At(parseValues(list, data).([]any), 0)
		return !javascript.IsTrue(operand)
	}
	return !javascript.IsTrue(parseValues(values, data))
}
