package jsonlogic_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	jsonlogic "github.com/diegoholiveira/jsonlogic/v3"
)

func TestSetProperty(t *testing.T) {
	rule := json.RawMessage(`{
		"set": [
			{"a": 1, "b": 2},
			"c",
			3
		]
	}`)

	expected := json.RawMessage(`{"a":1,"b":2,"c":3}`)

	output, err := jsonlogic.ApplyRaw(rule, nil)
	if err != nil {
		t.Fatal(err)
	}

	assert.JSONEq(t, string(expected), string(output))
}

func TestSetPropertyWithNonMapInput(t *testing.T) {
	rule := json.RawMessage(`{
		"set": [
			"not_a_map",
			"property",
			"value"
		]
	}`)

	expected := json.RawMessage(`"not_a_map"`)

	output, err := jsonlogic.ApplyRaw(rule, nil)
	if err != nil {
		t.Fatal(err)
	}

	assert.JSONEq(t, string(expected), string(output))
}

func TestGetJsonLogicWithSolvedVarsInvalidRule(t *testing.T) {
	rule := json.RawMessage(`invalid_json`)
	data := json.RawMessage(`{}`)

	_, err := jsonlogic.GetJsonLogicWithSolvedVars(rule, data)
	assert.Error(t, err)
}

func TestGetJsonLogicWithSolvedVarsInvalidData(t *testing.T) {
	rule := json.RawMessage(`{}`)
	data := json.RawMessage(`invalid_json`)

	_, err := jsonlogic.GetJsonLogicWithSolvedVars(rule, data)
	assert.Error(t, err)
}

func TestGetJsonLogicWithSolvedVarsOfARuleThatIsNotAnObject(t *testing.T) {
	tests := []struct{ rule, want string }{
		{`[{"==": [{"var": "a"}, 1]}, {"var": "a"}, 5]`, `[{"==": [1, 1]}, 1, 5]`},
		{`[]`, `[]`},
		{`5`, `5`},
		{`"a"`, `"a"`},
		{`true`, `true`},
		{`null`, `null`},
	}
	for _, tt := range tests {
		t.Run(tt.rule, func(t *testing.T) {
			output, err := jsonlogic.GetJsonLogicWithSolvedVars(json.RawMessage(tt.rule), json.RawMessage(`{"a": 1}`))
			assert.NoError(t, err)
			assert.JSONEq(t, tt.want, string(output))
		})
	}
}

func TestGetJsonLogicWithSolvedVarsReturnsAnErrorInsteadOfPanicking(t *testing.T) {
	jsonlogic.AddOperator("solved_vars_panic", func(values, data any) any { panic("boom") })

	tests := []struct{ rule, want string }{
		{`{"==": [{"var": {"unknown": 1}}, 1]}`, `The operator "unknown" is not supported`},
		{`{"==": [{"var": {"solved_vars_panic": 1}}, 1]}`, `jsonlogic: boom`},
	}
	for _, tt := range tests {
		t.Run(tt.rule, func(t *testing.T) {
			output, err := jsonlogic.GetJsonLogicWithSolvedVars(json.RawMessage(tt.rule), json.RawMessage(`{}`))
			assert.EqualError(t, err, tt.want)
			assert.Nil(t, output)
		})
	}

	_, err := jsonlogic.GetJsonLogicWithSolvedVars(json.RawMessage(tests[0].rule), json.RawMessage(`{}`))
	assert.ErrorAs(t, err, &jsonlogic.ErrInvalidOperator{})
}

func TestGetJsonLogicWithSolvedVarsNoData(t *testing.T) {
	rule := json.RawMessage(`{"var": "foo"}`)
	var data json.RawMessage = nil

	output, err := jsonlogic.GetJsonLogicWithSolvedVars(rule, data)
	if err != nil {
		t.Fatal(err)
	}

	expected := `{"var":"foo"}`
	assert.JSONEq(t, expected, string(output))
}

func TestSolveVarsBackToJsonLogicWithUnicodeChars(t *testing.T) {
	rule := json.RawMessage(`{">=":[{"var":"value"},10]}`)
	data := json.RawMessage(`{"value":20}`)

	output, err := jsonlogic.GetJsonLogicWithSolvedVars(rule, data)
	if err != nil {
		t.Fatal(err)
	}

	expected := `{">=":[20,10]}`
	assert.JSONEq(t, expected, string(output))
}

func TestGetVarWithOutOfBoundsArrayIndex(t *testing.T) {
	rule := json.RawMessage(`{"var": "items.999"}`)
	data := json.RawMessage(`{"items": [1, 2, 3]}`)

	output, err := jsonlogic.ApplyRaw(rule, data)
	assert.NoError(t, err)
	assert.JSONEq(t, `null`, string(output))
}

func TestGetVarWithOutOfBoundsArrayIndexReturnsDefault(t *testing.T) {
	rule := json.RawMessage(`{"var": ["items.999", "fallback"]}`)
	data := json.RawMessage(`{"items": [1, 2, 3]}`)

	output, err := jsonlogic.ApplyRaw(rule, data)
	assert.NoError(t, err)
	assert.JSONEq(t, `"fallback"`, string(output))
}

func TestGetVarWithNumericPathInArrayForm(t *testing.T) {
	cases := []struct {
		rule     string
		data     string
		expected string
	}{
		{rule: `{"var": [1]}`, data: `[10, 20, 30]`, expected: `20`},
		{rule: `{"var": [5, "fallback"]}`, data: `[10, 20, 30]`, expected: `"fallback"`},
		{rule: `{"var": [1]}`, data: `{"1": "one"}`, expected: `"one"`},
		{rule: `{"map": [{"var": "rows"}, {"var": [0, "none"]}]}`, data: `{"rows": [[1, 2], [], [3]]}`, expected: `[1, "none", 3]`},
	}

	for _, c := range cases {
		t.Run(c.rule, func(t *testing.T) {
			output, err := jsonlogic.ApplyRaw(json.RawMessage(c.rule), json.RawMessage(c.data))
			assert.NoError(t, err)
			assert.JSONEq(t, c.expected, string(output))
		})
	}
}

func TestSetPropertyWithMissingValueArgument(t *testing.T) {
	rule := json.RawMessage(`{"set": [{"a": 1, "b": 2}, "c"]}`)

	output, err := jsonlogic.ApplyRaw(rule, nil)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"a":1,"b":2}`, string(output))
}

func TestSetPropertyWithOnlyObjectArgument(t *testing.T) {
	rule := json.RawMessage(`{"set": [{"a": 1, "b": 2}]}`)

	output, err := jsonlogic.ApplyRaw(rule, nil)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"a":1,"b":2}`, string(output))
}

func TestSetPropertyWithValueFromData(t *testing.T) {
	data := json.RawMessage(`{"obj": {"cat": ["a", "b"]}, "arr": [{"cat": ["a", "b"]}, [1, 2]]}`)

	cases := []struct {
		name     string
		rule     string
		expected string
	}{
		{"object", `{"set": [{}, "k", {"var": "obj"}]}`, `{"k": {"cat": ["a", "b"]}}`},
		{"array", `{"set": [{}, "k", {"var": "arr"}]}`, `{"k": [{"cat": ["a", "b"]}, [1, 2]]}`},
		{"rule", `{"set": [{}, "k", {"cat": ["a", "b"]}]}`, `{"k": "ab"}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			output, err := jsonlogic.ApplyRaw(json.RawMessage(tc.rule), data)
			assert.NoError(t, err)
			assert.JSONEq(t, tc.expected, string(output))
		})
	}
}

func TestMissingWithKeysFromData(t *testing.T) {
	data := json.RawMessage(`{"keys": ["a", "b"], "key": "a", "a": 1}`)

	cases := []struct {
		name     string
		rule     string
		expected string
	}{
		{"missing var list", `{"missing": {"var": "keys"}}`, `["b"]`},
		{"missing var key", `{"missing": [{"var": "key"}, "b"]}`, `["b"]`},
		{"missing_some satisfied", `{"missing_some": [1, {"var": "keys"}]}`, `[]`},
		{"missing_some unsatisfied", `{"missing_some": [2, [{"var": "key"}, "b", "c"]]}`, `["b", "c"]`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			output, err := jsonlogic.ApplyRaw(json.RawMessage(tc.rule), data)
			assert.NoError(t, err)
			assert.JSONEq(t, tc.expected, string(output))
		})
	}
}

func TestMissingTreatsEmptyStringAsMissing(t *testing.T) {
	// json-logic-js: keys set to null or "" are missing.
	data := json.RawMessage(`{"a": 1, "b": "", "c": null, "d": 0, "e": false, "f": []}`)

	cases := []struct {
		name     string
		rule     string
		expected string
	}{
		{"missing", `{"missing": ["a", "b", "c", "d", "e", "f", "g"]}`, `["b", "c", "g"]`},
		{"missing_some satisfied", `{"missing_some": [1, ["a", "b"]]}`, `[]`},
		{"missing_some unsatisfied", `{"missing_some": [2, ["a", "b", "c"]]}`, `["b", "c"]`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			output, err := jsonlogic.ApplyRaw(json.RawMessage(tc.rule), data)
			assert.NoError(t, err)
			assert.JSONEq(t, tc.expected, string(output))
		})
	}
}

func TestSolvedVarsOfAConditionKeepTheVarsOfTheItems(t *testing.T) {
	tests := []struct{ name, rule, data, want string }{
		{
			"an item has it", `{"filter": [{"var": "l"}, {"==": [{"var": "ok"}, true]}]}`,
			`{"ok": true, "l": [{"ok": true}, {"ok": false}, {}]}`,
			`{"filter": [[{"ok": true}, {"ok": false}, {}], {"==": [{"var": "ok"}, true]}]}`,
		},
		{
			"only the outer data has it", `{"some": [{"var": "l"}, {"==": [{"var": "id"}, {"var": "wanted"}]}]}`,
			`{"wanted": 2, "l": [{"id": 1}, {"id": 2}]}`,
			`{"some": [[{"id": 1}, {"id": 2}], {"==": [{"var": "id"}, 2]}]}`,
		},
		{
			"default value", `{"all": [{"var": "l"}, {"var": ["x", 5]}]}`,
			`{"l": [{"x": 0}]}`, `{"all": [[{"x": 0}], {"var": ["x", 5]}]}`,
		},
		{
			"items not known", `{"none": [{"merge": [{"var": "l"}]}, {"var": "ok"}]}`,
			`{"ok": true, "l": [{"ok": false, "n": 1}]}`, `{"none": [{"merge": [[{"ok": false, "n": 1}]]}, {"var": "ok"}]}`,
		},
		{
			"nested condition", `{"filter": [{"var": "l"}, {"some": [{"var": "v"}, {"==": [{"var": "n"}, {"var": "x"}]}]}]}`,
			`{"n": 1, "x": 1, "l": [{"v": [{"n": 2}]}]}`,
			`{"filter": [[{"v": [{"n": 2}]}], {"some": [{"var": "v"}, {"==": [{"var": "n"}, {"var": "x"}]}]}]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			solved, err := jsonlogic.GetJsonLogicWithSolvedVars(json.RawMessage(tt.rule), json.RawMessage(tt.data))
			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(solved))

			// The solved rule gives the same result as the original one.
			want, err := jsonlogic.ApplyRaw(json.RawMessage(tt.rule), json.RawMessage(tt.data))
			require.NoError(t, err)
			got, err := jsonlogic.ApplyRaw(solved, json.RawMessage(tt.data))
			require.NoError(t, err)
			assert.JSONEq(t, string(want), string(got))
		})
	}
}

func TestSolvedVarsOfMapAndReduceKeepTheVarsOfTheItems(t *testing.T) {
	tests := []struct{ name, rule, data, want string }{
		{
			"map, an item has it", `{"map": [{"var": "l"}, {"*": [{"var": "qty"}, 2]}]}`,
			`{"qty": 9, "l": [{"qty": 1}, {"qty": 2}]}`,
			`{"map": [[{"qty": 1}, {"qty": 2}], {"*": [{"var": "qty"}, 2]}]}`,
		},
		{
			"map, only the outer data has it", `{"map": [{"var": "l"}, {"var": "x"}]}`,
			`{"x": 9, "l": [1, 2]}`, `{"map": [[1, 2], {"var": "x"}]}`,
		},
		{
			"map, position in the item", `{"map": [{"var": "0"}, {"var": 0}]}`,
			`[["a", "b"], 5]`, `{"map": [["a", "b"], {"var": 0}]}`,
		},
		{
			"reduce, current", `{"reduce": [{"var": "l"}, {"+": [{"var": "current"}, {"var": "accumulator"}]}, 0]}`,
			`{"current": 9, "l": [1, 2]}`,
			`{"reduce": [[1, 2], {"+": [{"var": "current"}, {"var": "accumulator"}]}, 0]}`,
		},
		{
			"reduce, the initial value is solved", `{"reduce": [{"var": "l"}, {"+": [{"var": "current"}, {"var": "accumulator"}]}, {"var": "accumulator"}]}`,
			`{"accumulator": 5, "l": [1, 2]}`,
			`{"reduce": [[1, 2], {"+": [{"var": "current"}, {"var": "accumulator"}]}, 5]}`,
		},
		{
			"inside another operator", `{"in": [{"var": "id"}, {"map": [{"var": "l"}, {"var": "id"}]}]}`,
			`{"id": 3, "l": [{"id": 1}, {"id": 2}]}`,
			`{"in": [3, {"map": [[{"id": 1}, {"id": 2}], {"var": "id"}]}]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			solved, err := jsonlogic.GetJsonLogicWithSolvedVars(json.RawMessage(tt.rule), json.RawMessage(tt.data))
			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(solved))

			// The solved rule gives the same result as the original one.
			want, err := jsonlogic.ApplyRaw(json.RawMessage(tt.rule), json.RawMessage(tt.data))
			require.NoError(t, err)
			got, err := jsonlogic.ApplyRaw(solved, json.RawMessage(tt.data))
			require.NoError(t, err)
			assert.JSONEq(t, string(want), string(got))
		})
	}
}
