package jsonlogic

import (
	"reflect"

	"github.com/diegoholiveira/jsonlogic/v3/internal/javascript"
)

// parsePair evaluates the operands of a list with exactly two items without
// allocating a slice for them. ok is false for any other shape.
func parsePair(values, data any) (a, b any, ok bool) {
	pair, isSlice := values.([]any)
	if !isSlice || len(pair) != 2 {
		return nil, nil, false
	}
	return parseValues(pair[0], data), parseValues(pair[1], data), true
}

func hardEquals(values, data any) any {
	a, b, ok := parsePair(values, data)
	if !ok {
		parsed := operands(values, data)
		a, b = javascript.At(parsed, 0), javascript.At(parsed, 1)
	}

	return strictEquals(a, b)
}

func isLessThan(values, data any) any {
	parsed := operands(values, data)
	if len(parsed) < 2 {
		return false
	}

	a := parsed[0]
	b := parsed[1]

	if len(parsed) >= 3 {
		c := parsed[2]

		return less(a, b) && less(b, c)
	}

	return less(a, b)
}

func isLessOrEqualThan(values, data any) any {
	parsed := operands(values, data)
	if len(parsed) < 2 {
		return false
	}

	a := parsed[0]
	b := parsed[1]

	if len(parsed) >= 3 {
		c := parsed[2]

		return lessOrEqual(a, b) && lessOrEqual(b, c)
	}

	return lessOrEqual(a, b)
}

func isGreaterThan(values, data any) any {
	parsed := operands(values, data)
	if len(parsed) < 2 {
		return false
	}
	a := parsed[0]
	b := parsed[1]

	if len(parsed) == 3 {
		c := parsed[2]

		return less(c, b) && less(b, a)
	}

	return less(b, a)
}

func isGreaterOrEqualThan(values, data any) any {
	parsed := operands(values, data)
	if len(parsed) < 2 {
		return false
	}

	a := parsed[0]
	b := parsed[1]

	if len(parsed) == 3 {
		c := parsed[2]

		return lessOrEqual(c, b) && lessOrEqual(b, a)
	}

	return lessOrEqual(b, a)
}

func isEqual(values, data any) any {
	a, b, ok := parsePair(values, data)
	if !ok {
		parsed := operands(values, data)
		a, b = javascript.At(parsed, 0), javascript.At(parsed, 1)
	}

	return equals(a, b)
}

// less reference javascript implementation
// https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/Less_than#description
func less(a, b any) bool {
	a, b = javascript.ToPrimitive(a), javascript.ToPrimitive(b)

	// If both values are strings, they are compared as strings,
	// based on the values of the Unicode code points they contain.
	aStr, aOk := a.(string)
	bStr, bOk := b.(string)
	if aOk && bOk {
		return bStr > aStr
	}

	// Otherwise the values are compared as numeric values.
	return javascript.ToNumber(b) > javascript.ToNumber(a)
}

// lessOrEqual is a <= b in javascript. It is not less || equals: like less, it
// converts null to 0, so null <= 0 is true, while null == 0 is false.
func lessOrEqual(a, b any) bool {
	a, b = javascript.ToPrimitive(a), javascript.ToPrimitive(b)

	aStr, aOk := a.(string)
	bStr, bOk := b.(string)
	if aOk && bOk {
		return aStr <= bStr
	}

	return javascript.ToNumber(a) <= javascript.ToNumber(b)
}

// strictEquals is a === b in javascript.
func strictEquals(a, b any) bool {
	switch a.(type) {
	case nil, bool, float64, string:
		return a == b
	case []any, map[string]any:
		return sameContainer(a, b)
	}
	return sameValue(a, b)
}

// sameValue compares values of types that only a custom operator can give. Go panics when it
// compares some of them, such as []string: they are never equal.
func sameValue(a, b any) (same bool) {
	defer func() {
		if recover() != nil {
			same = false
		}
	}()
	return a == b
}

// sameContainer reports whether a and b are the same list or object, not a copy with the
// same items. Empty lists are never the same one, since Go cannot tell them apart.
func sameContainer(a, b any) bool {
	switch a := a.(type) {
	case []any:
		b, ok := b.([]any)
		return ok && len(a) > 0 && len(a) == len(b) && &a[0] == &b[0]
	case map[string]any:
		b, ok := b.(map[string]any)
		return ok && reflect.ValueOf(a).Pointer() == reflect.ValueOf(b).Pointer()
	}
	return false
}

func isNullish(value any) bool {
	return value == nil || value == javascript.UndefinedType{}
}

func equals(a, b any) bool {
	// null and a missing operand are only equal to each other
	if isNullish(a) || isNullish(b) {
		return isNullish(a) && isNullish(b)
	}

	// two lists or objects are equal only when they are the same one
	if isContainer(a) && isContainer(b) {
		return sameContainer(a, b)
	}
	a, b = javascript.ToPrimitive(a), javascript.ToPrimitive(b)

	_, aOk := a.(string)
	_, bOk := b.(string)
	if aOk && bOk {
		return a == b
	}

	return javascript.ToNumber(a) == javascript.ToNumber(b)
}
