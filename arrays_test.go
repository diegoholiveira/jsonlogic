package jsonlogic

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestContainsAll(t *testing.T) {
	tests := []struct {
		name     string
		rule     string
		data     string
		expected string
	}{
		{
			name:     "all elements present",
			rule:     `{"contains_all": [["a", "b", "c"], ["a", "b"]]}`,
			data:     `{}`,
			expected: "true",
		},
		{
			name:     "all elements present - exact match",
			rule:     `{"contains_all": [["a", "b"], ["a", "b"]]}`,
			data:     `{}`,
			expected: "true",
		},
		{
			name:     "some elements missing",
			rule:     `{"contains_all": [["a", "b"], ["a", "b", "c"]]}`,
			data:     `{}`,
			expected: "false",
		},
		{
			name:     "empty required array",
			rule:     `{"contains_all": [["a", "b", "c"], []]}`,
			data:     `{}`,
			expected: "true",
		},
		{
			name:     "empty search array",
			rule:     `{"contains_all": [[], ["a"]]}`,
			data:     `{}`,
			expected: "false",
		},
		{
			name:     "with variable",
			rule:     `{"contains_all": [{"var": "selected"}, ["vip", "premium"]]}`,
			data:     `{"selected": ["vip", "premium", "gold"]}`,
			expected: "true",
		},
		{
			name:     "with variable - missing element",
			rule:     `{"contains_all": [{"var": "selected"}, ["vip", "diamond"]]}`,
			data:     `{"selected": ["vip", "premium", "gold"]}`,
			expected: "false",
		},
		{
			name:     "with numbers",
			rule:     `{"contains_all": [[1, 2, 3, 4], [1, 3]]}`,
			data:     `{}`,
			expected: "true",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result bytes.Buffer
			err := Apply(strings.NewReader(tt.rule), strings.NewReader(tt.data), &result)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if strings.TrimSpace(result.String()) != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, result.String())
			}
		})
	}
}

func TestContainsAny(t *testing.T) {
	tests := []struct {
		name     string
		rule     string
		data     string
		expected string
	}{
		{
			name:     "one element present",
			rule:     `{"contains_any": [["a", "b", "c"], ["x", "b"]]}`,
			data:     `{}`,
			expected: "true",
		},
		{
			name:     "multiple elements present",
			rule:     `{"contains_any": [["a", "b", "c"], ["a", "c"]]}`,
			data:     `{}`,
			expected: "true",
		},
		{
			name:     "no elements present",
			rule:     `{"contains_any": [["a", "b", "c"], ["x", "y"]]}`,
			data:     `{}`,
			expected: "false",
		},
		{
			name:     "empty check array",
			rule:     `{"contains_any": [["a", "b", "c"], []]}`,
			data:     `{}`,
			expected: "false",
		},
		{
			name:     "empty search array",
			rule:     `{"contains_any": [[], ["a"]]}`,
			data:     `{}`,
			expected: "false",
		},
		{
			name:     "with variable",
			rule:     `{"contains_any": [{"var": "tags"}, ["urgent", "important"]]}`,
			data:     `{"tags": ["normal", "urgent"]}`,
			expected: "true",
		},
		{
			name:     "with variable - no match",
			rule:     `{"contains_any": [{"var": "tags"}, ["urgent", "important"]]}`,
			data:     `{"tags": ["normal", "low"]}`,
			expected: "false",
		},
		{
			name:     "with numbers",
			rule:     `{"contains_any": [[1, 2, 3], [5, 3, 7]]}`,
			data:     `{}`,
			expected: "true",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result bytes.Buffer
			err := Apply(strings.NewReader(tt.rule), strings.NewReader(tt.data), &result)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if strings.TrimSpace(result.String()) != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, result.String())
			}
		})
	}
}

func TestContainsNone(t *testing.T) {
	tests := []struct {
		name     string
		rule     string
		data     string
		expected string
	}{
		{
			name:     "no elements present",
			rule:     `{"contains_none": [["a", "b", "c"], ["x", "y"]]}`,
			data:     `{}`,
			expected: "true",
		},
		{
			name:     "one element present",
			rule:     `{"contains_none": [["a", "b", "c"], ["x", "b"]]}`,
			data:     `{}`,
			expected: "false",
		},
		{
			name:     "all elements present",
			rule:     `{"contains_none": [["a", "b", "c"], ["a", "b"]]}`,
			data:     `{}`,
			expected: "false",
		},
		{
			name:     "empty check array",
			rule:     `{"contains_none": [["a", "b", "c"], []]}`,
			data:     `{}`,
			expected: "true",
		},
		{
			name:     "empty search array",
			rule:     `{"contains_none": [[], ["a"]]}`,
			data:     `{}`,
			expected: "true",
		},
		{
			name:     "with variable - blocked words not present",
			rule:     `{"contains_none": [{"var": "content"}, ["spam", "blocked"]]}`,
			data:     `{"content": ["hello", "world"]}`,
			expected: "true",
		},
		{
			name:     "with variable - blocked word present",
			rule:     `{"contains_none": [{"var": "content"}, ["spam", "blocked"]]}`,
			data:     `{"content": ["hello", "spam"]}`,
			expected: "false",
		},
		{
			name:     "with numbers",
			rule:     `{"contains_none": [[1, 2, 3], [7, 8, 9]]}`,
			data:     `{}`,
			expected: "true",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result bytes.Buffer
			err := Apply(strings.NewReader(tt.rule), strings.NewReader(tt.data), &result)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if strings.TrimSpace(result.String()) != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, result.String())
			}
		})
	}
}

func TestContainsObjectsAndLists(t *testing.T) {
	tests := []struct {
		name, lists    string
		all, any, none bool
	}{
		{"same object", `[[{"a": 1, "b": 2}], [{"b": 2, "a": 1}]]`, true, true, false},
		{"another object", `[[{"a": 1, "b": 2}], [{"a": 1, "b": 3}]]`, false, false, true},
		{"object with fewer keys", `[[{"a": 1, "b": 2}], [{"a": 1, "c": 2}]]`, false, false, true},
		{"one of the objects", `[[{"a": 1, "b": 2}], [{"a": 1, "b": 2}, {"a": 2, "b": 2}]]`, false, true, false},
		{"same list", `[[[1, "a"], 2], [[1, "a"]]]`, true, true, false},
		{"list in another order", `[[[1, "a"]], [["a", 1]]]`, false, false, true},
		{"empty list", `[[[]], [[]]]`, true, true, false},
		{"nested", `[[{"a": [{"x": null, "y": [1]}], "b": 1}], [{"a": [{"x": null, "y": [1]}], "b": 1}]]`, true, true, false},
		{"object and list", `[[{"a": 1, "b": 2}], [[1, 2]]]`, false, false, true},
		{"number and text inside", `[[[1]], [["1"]]]`, false, false, true},
		{"after another object", `[[{"a": 1, "b": 1}, "x"], ["x"]]`, true, true, false},
	}
	for _, tt := range tests {
		for operator, want := range map[string]bool{"contains_all": tt.all, "contains_any": tt.any, "contains_none": tt.none} {
			t.Run(tt.name+" "+operator, func(t *testing.T) {
				// Objects from the data, where they may have any number of keys.
				var lists any
				assert.NoError(t, json.Unmarshal([]byte(tt.lists), &lists))
				data := map[string]any{"x": lists.([]any)[0], "y": lists.([]any)[1]}

				rule := map[string]any{operator: []any{map[string]any{"var": "x"}, map[string]any{"var": "y"}}}
				result, err := ApplyInterface(rule, data)
				assert.NoError(t, err)
				assert.Equal(t, want, result)
			})
		}
	}
}

// Go cannot recover from a stack overflow, so too many levels must give an error before that.
func TestContainsTooManyNestedLevels(t *testing.T) {
	nested := func(levels int) any {
		var value any
		for i := 0; i < levels; i++ {
			value = []any{value}
		}
		return value
	}
	AddOperator("nested_lists", func(values, data any) any { return []any{nested(int(values.(float64)))} })
	contains := func(levels float64) any {
		list := map[string]any{"nested_lists": levels}
		return map[string]any{"contains_any": []any{list, list}}
	}

	result, err := ApplyInterface(contains(10_000), nil)
	assert.NoError(t, err)
	assert.Equal(t, true, result)

	_, err = ApplyInterface(contains(200_000), nil)
	assert.EqualError(t, err, "jsonlogic: the value has too many nested levels")
}
