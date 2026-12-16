package jsonlogic

import (
	"math"
	"strings"

	"github.com/diegoholiveira/jsonlogic/v3/internal/javascript"
)

func substr(values, data any) any {
	parsed := operands(values, data)

	runes := []rune(javascript.ToString(javascript.At(parsed, 0)))
	length := len(runes)

	// Same as String.prototype.substr in json-logic-js: a negative start
	// counts from the end (clamped to 0) and a start past the end gives "".
	// Bound the floating-point inputs before converting them to indexes.
	start := float64(0)
	if len(parsed) > 1 {
		start = math.Trunc(toNumber(parsed[1]))
	}
	if start >= float64(length) {
		return ""
	}
	from := 0
	if start > -float64(length) {
		from = int(start)
		if from < 0 {
			from += length
		}
	}

	to := length
	if len(parsed) > 2 {
		n := toNumber(parsed[2])
		switch {
		case math.IsNaN(n), n <= -float64(length-from):
			return ""
		case n < 0:
			// a negative length drops that many characters from the end
			to = from + int(float64(length-from)+n)
		case n < float64(length-from):
			to = from + int(n)
		}
	}

	if to <= from {
		return ""
	}

	return string(runes[from:to])
}

func concat(values, data any) any {
	values = parseValues(values, data)
	inputSlice, ok := values.([]any)
	if !ok {
		return toText(values)
	}

	if len(inputSlice) == 0 {
		return ""
	}

	if len(inputSlice) == 1 {
		return toText(inputSlice[0])
	}

	var s strings.Builder

	for _, text := range inputSlice {
		s.WriteString(toText(text))
	}

	return s.String()
}

// toText converts an operand to a string like String() does in JavaScript, but null becomes
// an empty string, like Array.prototype.join does in json-logic-js.
func toText(value any) string {
	if value == nil {
		return ""
	}
	return javascript.ToString(value)
}
