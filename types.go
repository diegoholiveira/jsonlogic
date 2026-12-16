package jsonlogic

import (
	"math"

	"github.com/diegoholiveira/jsonlogic/v3/internal/javascript"
)

func toNumber(value any) float64 {
	return javascript.ToNumber(value)
}

func isPrimitive(obj any) bool {
	switch obj.(type) {
	case bool, string, float64:
		return true
	}
	return false
}

func isContainer(obj any) bool {
	switch obj.(type) {
	case []any, map[string]any:
		return true
	}
	return false
}

// normalizeNumbers converts Go numeric values to float64, the type encoding/json
// uses for numbers, including inside []any and map[string]any. Any other value is
// returned unchanged. Containers are copied only when they hold a value to convert.
func normalizeNumbers(value any) any {
	normalized, _ := convertNumbers(value)
	return normalized
}

// convertNumbers also reports whether anything was converted.
func convertNumbers(value any) (any, bool) {
	switch v := value.(type) {
	case int:
		return float64(v), true
	case int8:
		return float64(v), true
	case int16:
		return float64(v), true
	case int32:
		return float64(v), true
	case int64:
		return float64(v), true
	case uint:
		return float64(v), true
	case uint8:
		return float64(v), true
	case uint16:
		return float64(v), true
	case uint32:
		return float64(v), true
	case uint64:
		return float64(v), true
	case float32:
		return float64(v), true
	case []any:
		var out []any
		for i, item := range v {
			if converted, ok := convertNumbers(item); ok {
				if out == nil {
					out = append(out, v...)
				}
				out[i] = converted
			}
		}
		if out != nil {
			return out, true
		}
	case map[string]any:
		var out map[string]any
		for key, item := range v {
			if converted, ok := convertNumbers(item); ok {
				if out == nil {
					out = make(map[string]any, len(v))
					for k, original := range v {
						out[k] = original
					}
				}
				out[key] = converted
			}
		}
		if out != nil {
			return out, true
		}
	}
	return value, false
}

// jsonOutput prepares a result to be written as JSON.
func jsonOutput(result any) (output any, err error) {
	defer func() {
		if recover() != nil {
			err = javascript.ErrTooManyLevels
		}
	}()

	output, _ = withoutNegativeZeros(result, 0)
	return output, nil
}

// withoutNegativeZeros replaces -0 with 0 in a result that will be written as JSON, like
// JSON.stringify does, and reports whether it replaced any. Inside a rule, -0 must keep its
// sign: 1 / -0 is -Infinity. Containers may belong to the data, so they are copied.
func withoutNegativeZeros(value any, depth int) (any, bool) {
	javascript.CheckDepth(depth)

	switch v := value.(type) {
	case float64:
		if v == 0 && math.Signbit(v) {
			return float64(0), true
		}
	case []any:
		var out []any
		for i, item := range v {
			if replaced, ok := withoutNegativeZeros(item, depth+1); ok {
				if out == nil {
					out = append(out, v...)
				}
				out[i] = replaced
			}
		}
		if out != nil {
			return out, true
		}
	case map[string]any:
		var out map[string]any
		for key, item := range v {
			if replaced, ok := withoutNegativeZeros(item, depth+1); ok {
				if out == nil {
					out = make(map[string]any, len(v))
					for k, original := range v {
						out[k] = original
					}
				}
				out[key] = replaced
			}
		}
		if out != nil {
			return out, true
		}
	}
	return value, false
}

// checkNesting panics if a value has too many nested levels to be copied.
func checkNesting(value any, depth int) {
	switch v := value.(type) {
	case []any:
		javascript.CheckDepth(depth)
		for _, item := range v {
			checkNesting(item, depth+1)
		}
	case map[string]any:
		javascript.CheckDepth(depth)
		for _, item := range v {
			checkNesting(item, depth+1)
		}
	}
}
