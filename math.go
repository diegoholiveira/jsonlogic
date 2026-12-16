package jsonlogic

import (
	"math"

	"github.com/diegoholiveira/jsonlogic/v3/internal/javascript"
)

// positiveZero replaces -0 with 0. encoding/json writes -0 as "-0", but JSON.stringify
// writes it as "0".
func positiveZero(n float64) float64 {
	if n == 0 {
		return 0
	}
	return n
}

func mod(values, data any) any {
	parsed := operands(values, data)

	a := toNumber(javascript.At(parsed, 0))
	b := toNumber(javascript.At(parsed, 1))

	return positiveZero(math.Mod(a, b))
}

func abs(values, data any) any {
	parsed := parseValues(values, data)
	parsedAsSlice, ok := parsed.([]any)
	if !ok {
		return math.Abs(toNumber(parsed))
	}

	if len(parsedAsSlice) == 0 {
		return float64(0)
	}

	return math.Abs(toNumber(parsedAsSlice[0]))
}

func sum(values, data any) any {
	parsed := parseValues(values, data)
	parsedAsSlice, ok := parsed.([]any)
	if !ok {
		return positiveZero(toNumber(parsed))
	}

	sum := float64(0)

	for _, n := range parsedAsSlice {
		sum += toNumber(n)
	}

	return sum
}

func minus(values, data any) any {
	parsed := operands(values, data)
	if len(parsed) == 0 {
		return float64(0)
	}

	if len(parsed) == 1 {
		return positiveZero(-toNumber(parsed[0]))
	}

	sum := toNumber(parsed[0])

	for i := 1; len(parsed) > i; i++ {
		sum -= toNumber(parsed[i])
	}

	return positiveZero(sum)
}

func mult(values, data any) any {
	parsed := operands(values, data)
	if len(parsed) == 0 {
		return float64(1)
	}

	sum := float64(1)

	for _, n := range parsed {
		sum *= toNumber(n)
	}

	return positiveZero(sum)
}

func div(values, data any) any {
	parsed := operands(values, data)
	if len(parsed) == 0 {
		return float64(0)
	}

	sum := toNumber(parsed[0])

	for i := 1; len(parsed) > i; i++ {
		sum = sum / toNumber(parsed[i])
	}

	return positiveZero(sum)
}

func max(values, data any) any {
	parsed := operands(values, data)

	size := len(parsed)
	if size == 0 {
		return nil
	}

	// NaN is neither smaller nor bigger than any number, so it stays once it is found.
	bigger := toNumber(parsed[0])

	for i := 1; i < size; i++ {
		if n := toNumber(parsed[i]); n > bigger || math.IsNaN(n) {
			bigger = n
		}
	}

	return positiveZero(bigger)
}

func min(values, data any) any {
	parsed := operands(values, data)

	size := len(parsed)
	if size == 0 {
		return nil
	}

	// NaN is neither smaller nor bigger than any number, so it stays once it is found.
	smallest := toNumber(parsed[0])

	for i := 1; i < size; i++ {
		if n := toNumber(parsed[i]); smallest > n || math.IsNaN(n) {
			smallest = n
		}
	}

	return positiveZero(smallest)
}
