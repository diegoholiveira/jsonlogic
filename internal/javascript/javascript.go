// Package javascript converts and tests values like JavaScript does.
package javascript

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
)

// UndefinedType is the type of undefined, the value of an operand that is missing.
type UndefinedType struct{}

// At returns the value at an index, or UndefinedType when it is out of bounds, like values[index]
// in JavaScript.
func At(values []any, index int) any {
	if index >= 0 && index < len(values) {
		return values[index]
	}
	return UndefinedType{}
}

// ToNumber converts a value to a number like Number() does in JavaScript.
//
// Examples:
//
//	ToNumber(" 3.14 ")      // Returns: 3.14
//	ToNumber("0x10")        // Returns: 16
//	ToNumber("abc")         // Returns: NaN
//	ToNumber(true)          // Returns: 1
//	ToNumber(nil)           // Returns: 0
//	ToNumber([]any{"5"})    // Returns: 5
func ToNumber(v any) float64 {
	switch value := v.(type) {
	case nil:
		return 0
	case float64:
		return value
	case bool:
		if value {
			return 1
		}
		return 0
	case string:
		return parseNumber(value)
	case []any: // A list converts to a string first: [5] is 5 and [] is 0.
		return parseNumber(ToString(value))
	}
	return math.NaN() // undefined and objects
}

// parseNumber converts a string like Number() does in JavaScript. ParseFloat is not enough:
// it accepts "inf", "1_000" and "0x1p4", and does not accept "0x10".
func parseNumber(s string) float64 {
	s = strings.TrimFunc(s, isSpace)
	if s == "" {
		return 0
	}

	if len(s) > 2 && s[0] == '0' {
		switch s[1] {
		case 'x', 'X':
			return parseInteger(s[2:], 16)
		case 'o', 'O':
			return parseInteger(s[2:], 8)
		case 'b', 'B':
			return parseInteger(s[2:], 2)
		}
	}

	switch s {
	case "Infinity", "+Infinity":
		return math.Inf(1)
	case "-Infinity":
		return math.Inf(-1)
	}

	if strings.ContainsRune(s, '_') || strings.Trim(s, "0123456789+-.eE") != "" {
		return math.NaN()
	}
	n, err := strconv.ParseFloat(s, 64)
	// Out of range, ParseFloat gives the same infinity as JavaScript.
	if err != nil && !errors.Is(err, strconv.ErrRange) {
		return math.NaN()
	}
	return n
}

// parseInteger gives NaN when a character is not a digit of the base.
func parseInteger(digits string, base float64) float64 {
	var n float64
	for _, c := range digits {
		digit := math.Inf(1)
		switch {
		case c >= '0' && c <= '9':
			digit = float64(c - '0')
		case c >= 'a' && c <= 'f':
			digit = float64(c-'a') + 10
		case c >= 'A' && c <= 'F':
			digit = float64(c-'A') + 10
		}
		if digit >= base {
			return math.NaN()
		}
		n = n*base + digit
	}
	return n
}

// isSpace reports whether JavaScript ignores the character around a number. Unlike
// unicode.IsSpace, that includes the byte order mark and excludes U+0085.
func isSpace(r rune) bool {
	return r == 0xFEFF || (r != 0x85 && unicode.IsSpace(r))
}

// ToPrimitive converts lists and objects to strings, which is what JavaScript does before it
// compares them with other values. Any other value is returned unchanged.
func ToPrimitive(value any) any {
	switch value.(type) {
	case []any, map[string]any:
		return ToString(value)
	}
	return value
}

// ToString converts a value to a string like String() does in JavaScript.
//
// Examples:
//
//	ToString(nil)                 // Returns: "null"
//	ToString(true)                // Returns: "true"
//	ToString(1e21)                // Returns: "1e+21"
//	ToString([]any{1, nil, "a"})  // Returns: "1,,a"
//	ToString(map[string]any{})    // Returns: "[object Object]"
func ToString(value any) string {
	return toString(value, 0)
}

func toString(value any, depth int) string {
	switch v := value.(type) {
	case nil:
		return "null"
	case UndefinedType:
		return "undefined"
	case string:
		return v
	case bool:
		return strconv.FormatBool(v)
	case float64:
		return formatNumber(v)
	case []any:
		// Like Array.prototype.join: items are joined with commas and null
		// items become empty strings.
		CheckDepth(depth)
		items := make([]string, len(v))
		for i, item := range v {
			if item != nil {
				items[i] = toString(item, depth+1)
			}
		}
		return strings.Join(items, ",")
	case map[string]any:
		return "[object Object]"
	}
	return fmt.Sprint(value)
}

func formatNumber(n float64) string {
	abs := math.Abs(n)
	switch {
	case math.IsInf(n, 1):
		return "Infinity"
	case math.IsInf(n, -1):
		return "-Infinity"
	case n == 0: // also -0
		return "0"
	case abs >= 1e21 || abs < 1e-6:
		// Go writes at least two digits in the exponent, JavaScript writes "1e-7".
		s := strconv.FormatFloat(n, 'e', -1, 64)
		exponent := strings.IndexByte(s, 'e') + 2
		return s[:exponent] + strings.TrimLeft(s[exponent:], "0")
	}
	return strconv.FormatFloat(n, 'f', -1, 64)
}

// IsTrue reports whether a value is truthy. Like in json-logic-js, an empty list is not. Unlike
// there, an empty object is not either. Types that JSON does not have are never truthy.
func IsTrue(obj any) bool {
	switch v := obj.(type) {
	case bool:
		return v
	case float64:
		return v != 0 && !math.IsNaN(v)
	case string:
		return len(v) > 0
	case []any:
		return len(v) > 0
	case map[string]any:
		return len(v) > 0
	}
	return false
}

// ErrTooManyLevels is the panic value of CheckDepth.
var ErrTooManyLevels = errors.New("jsonlogic: the value has too many nested levels")

// maxDepth is ten times the levels that encoding/json accepts in its input.
const maxDepth = 100_000

// CheckDepth panics when a recursive function goes too deep into a value. A panic can be
// recovered, but the stack overflow that would come later ends the process.
func CheckDepth(depth int) {
	if depth > maxDepth {
		panic(ErrTooManyLevels)
	}
}
