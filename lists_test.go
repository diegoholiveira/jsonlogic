package jsonlogic_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	jsonlogic "github.com/diegoholiveira/jsonlogic/v3"
)

func TestFilterParseTheSubjectFromFirstPosition(t *testing.T) {
	rule := strings.NewReader(`{"filter": [
		[1,2,3,4,5],
		{"%":[{"var":""},2]}
	]}`)

	var result bytes.Buffer

	err := jsonlogic.Apply(rule, nil, &result)
	assert.Nil(t, err)
	assert.JSONEq(t, `[1,3,5]`, result.String())
}

func TestFilterParseTheSubjectFromNullValue(t *testing.T) {
	rule := strings.NewReader(`{"filter": [
		null,
		{"%":[{"var":""},2]}
	]}`)

	var result bytes.Buffer

	err := jsonlogic.Apply(rule, nil, &result)
	assert.Nil(t, err)
	assert.JSONEq(t, `[]`, result.String())
}

func TestReduceSkipNullValues(t *testing.T) {
	rule := strings.NewReader(`{"reduce": [
		[1,2,null,4,5],
		{"+":[{"var":"current"}, {"var":"accumulator"}]},
		0
	]}`)

	var result bytes.Buffer

	err := jsonlogic.Apply(rule, nil, &result)
	assert.Nil(t, err)
	assert.JSONEq(t, `12`, result.String())
}

func TestReduceBoolValues(t *testing.T) {
	rule := strings.NewReader(`{"reduce": [
		[true,false,true,null],
		{"or":[{"var":"current"}, {"var":"accumulator"}]},
		false
	]}`)

	var result bytes.Buffer

	err := jsonlogic.Apply(rule, nil, &result)
	assert.Nil(t, err)
	assert.JSONEq(t, `true`, result.String())
}

func TestReduceStringValues(t *testing.T) {
	rule := strings.NewReader(`{"reduce": [
		["a",null,"b"],
		{"cat":[{"var":"current"}, {"var":"accumulator"}]},
		""
	]}`)

	var result bytes.Buffer

	err := jsonlogic.Apply(rule, nil, &result)
	assert.Nil(t, err)
	assert.JSONEq(t, `"ba"`, result.String())
}

func TestFilterWithMissingLogicArgument(t *testing.T) {
	// filter needs [array, logic]; omitting the logic argument must not panic.
	rule := strings.NewReader(`{"filter": [[1,2,3]]}`)

	var result bytes.Buffer
	err := jsonlogic.Apply(rule, nil, &result)
	assert.NoError(t, err)
	assert.JSONEq(t, `[]`, result.String())
}

func TestMapWithMissingLogicArgument(t *testing.T) {
	// map needs [array, logic]; omitting the logic argument must not panic.
	rule := strings.NewReader(`{"map": [[1,2,3]]}`)

	var result bytes.Buffer
	err := jsonlogic.Apply(rule, nil, &result)
	assert.NoError(t, err)
	assert.JSONEq(t, `[null, null, null]`, result.String())
}

func TestReduceWithMissingInitialValue(t *testing.T) {
	// reduce needs [array, logic, initial]; without it, the accumulator starts as null.
	rule := strings.NewReader(`{"reduce": [
		[1,2,3],
		{"+":[{"var":"current"},{"var":"accumulator"}]}
	]}`)

	var result bytes.Buffer
	err := jsonlogic.Apply(rule, nil, &result)
	assert.NoError(t, err)
	assert.JSONEq(t, `6`, result.String())
}

// TestAllSeesOuterDataVar proves that a condition inside "all" can reference a
// variable from the outer data context, not just from the current element.
// The primitive elements (5) have no "expected" key, so the only way to resolve
// {"var":"expected"} is from outer data — the bug resolves it against the element
// instead and gets nil, making every element fail the condition.
func TestAllSeesOuterDataVar(t *testing.T) {
	rule := strings.NewReader(`{"all": [{"var": "items"}, {"==": [{"var": ""}, {"var": "expected"}]}]}`)
	data := strings.NewReader(`{"items": [5, 5, 5], "expected": 5}`)

	var result bytes.Buffer
	err := jsonlogic.Apply(rule, data, &result)
	assert.NoError(t, err)
	assert.JSONEq(t, `true`, result.String())
}

// TestAllSeesOuterDataVarWithRelativeElementVar is the "all" analog of TestIssue81.
// The condition mixes {"var":".B"} (current element's field) with {"var":"B"} (outer data).
// The bug resolves both against the element, making {"var":"B"} shadow the outer value
// and causing the != to evaluate as 1!=1 (false) instead of 1!=2 (true).
func TestAllSeesOuterDataVarWithRelativeElementVar(t *testing.T) {
	rule := strings.NewReader(`{"all": [{"var": "A"}, {"!=": [{"var": ".B"}, {"var": "B"}]}]}`)
	data := strings.NewReader(`{"A": [{"B": 1}, {"B": 1}], "B": 2}`)

	var result bytes.Buffer
	err := jsonlogic.Apply(rule, data, &result)
	assert.NoError(t, err)
	assert.JSONEq(t, `true`, result.String())
}

func TestArrayOperatorsCompareItemsWithOuterValues(t *testing.T) {
	data := json.RawMessage(`{
		"items": ["ab", "c"],
		"target": {"cat": ["a", "b"]},
		"list": [{"cat": ["a", "b"]}, "c"]
	}`)

	cases := []struct {
		name     string
		rule     string
		expected string
	}{
		{"filter equals object", `{"filter": [{"var": "items"}, {"==": [{"var": ""}, {"var": "target"}]}]}`, `[]`},
		{"filter in array", `{"filter": [{"var": "items"}, {"in": [{"var": ""}, {"var": "list"}]}]}`, `["c"]`},
		{"some in array", `{"some": [["ab"], {"in": [{"var": ""}, {"var": "list"}]}]}`, `false`},
		{"all in array", `{"all": [{"var": "items"}, {"in": [{"var": ""}, {"var": "list"}]}]}`, `false`},
		{"none in array", `{"none": [["ab"], {"in": [{"var": ""}, {"var": "list"}]}]}`, `true`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			output, err := jsonlogic.ApplyRaw(json.RawMessage(tc.rule), data)
			assert.NoError(t, err)
			assert.JSONEq(t, tc.expected, string(output))
		})
	}
}

func TestReduceInitialValueFromOuterData(t *testing.T) {
	rule := json.RawMessage(`{"filter": [[1, 2, 3], {">": [
		{"reduce": [[1, 2], {"+": [{"var": "current"}, {"var": "accumulator"}]}, {"var": "base"}]},
		{"var": ""}
	]}]}`)
	data := json.RawMessage(`{"base": 0}`)

	output, err := jsonlogic.ApplyRaw(rule, data)
	assert.NoError(t, err)
	assert.JSONEq(t, `[1, 2]`, string(output))
}

func TestReduceUsesAnInitialObjectFromDataAsItIs(t *testing.T) {
	data := json.RawMessage(`{"init": {"+": [1, 2]}}`)
	reduce := `{"reduce": [[1], {"var": "accumulator"}, {"var": "init"}]}`

	cases := []struct{ name, rule, expected string }{
		{"reduce", reduce, `{"+": [1, 2]}`},
		{"filter", `{"filter": [[1], ` + reduce + `]}`, `[1]`},
		{"some", `{"some": [[1], ` + reduce + `]}`, `true`},
		{"all", `{"all": [[1], ` + reduce + `]}`, `true`},
		{"none", `{"none": [[1], ` + reduce + `]}`, `false`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			output, err := jsonlogic.ApplyRaw(json.RawMessage(tc.rule), data)
			assert.NoError(t, err)
			assert.JSONEq(t, tc.expected, string(output))
		})
	}
}

func TestInStringConvertsTheValueToString(t *testing.T) {
	// Expected values match json-logic-js, where "in" uses String.prototype.indexOf
	// and so turns the value into a string first.
	data := json.RawMessage(`{"code": 200, "vip": true}`)

	cases := []struct {
		name     string
		rule     string
		expected string
	}{
		{"string", `{"in": ["Spring", "Springfield"]}`, `true`},
		{"number found", `{"in": [1, "123"]}`, `true`},
		{"number not found", `{"in": [5, "123"]}`, `false`},
		{"decimal number", `{"in": [1.5, "a1.5b"]}`, `true`},
		{"number from data", `{"in": [{"var": "code"}, "100,200,300"]}`, `true`},
		{"true", `{"in": [true, "it is true"]}`, `true`},
		{"false", `{"in": [false, "abc"]}`, `false`},
		{"null", `{"in": [null, "abc"]}`, `false`},
		{"missing value", `{"in": [{"var": "country"}, "US CA"]}`, `false`},
		{"missing value in or", `{"or": [{"in": [{"var": "country"}, "US CA"]}, {"var": "vip"}]}`, `true`},
		{"array", `{"in": [[1, 2], "x1,2y"]}`, `true`},
		{"array with null", `{"in": [[1, null, "a"], "1,,a"]}`, `true`},
		{"object", `{"in": [{"var": ""}, "[object Object]"]}`, `true`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			output, err := jsonlogic.ApplyRaw(json.RawMessage(tc.rule), data)
			assert.NoError(t, err)
			assert.JSONEq(t, tc.expected, string(output))
		})
	}
}

func TestInListComparesStrictly(t *testing.T) {
	// Expected values match json-logic-js, where "in" uses Array.prototype.indexOf
	// and so compares with ===: the items are not converted to the type of the value.
	data := json.RawMessage(`{"qty": 5, "zero": 0, "items": ["5", " 5"]}`)

	cases := []struct {
		name     string
		rule     string
		expected string
	}{
		{"same number", `{"in": [5, [1, 5]]}`, `true`},
		{"same number from data", `{"in": [{"var": "qty"}, [1, 5]]}`, `true`},
		{"same number after other types", `{"in": [5, ["5", null, true, 5]]}`, `true`},
		{"number and numeric string", `{"in": [5, ["5"]]}`, `false`},
		{"number and numeric string with whitespace", `{"in": [5, [" 5", "5\n"]]}`, `false`},
		{"number and numeric strings from data", `{"in": [{"var": "qty"}, {"var": "items"}]}`, `false`},
		{"zero and empty string", `{"in": [{"var": "zero"}, [""]]}`, `false`},
		{"zero and blank string", `{"in": [0, ["  "]]}`, `false`},
		{"zero and null", `{"in": [0, [null]]}`, `false`},
		{"zero and false", `{"in": [0, [false]]}`, `false`},
		{"one and true", `{"in": [1, [true]]}`, `false`},
		{"numeric string and number", `{"in": ["5", [5]]}`, `false`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			output, err := jsonlogic.ApplyRaw(json.RawMessage(tc.rule), data)
			assert.NoError(t, err)
			assert.JSONEq(t, tc.expected, string(output))

			var rule, input any
			assert.NoError(t, json.Unmarshal([]byte(tc.rule), &rule))
			assert.NoError(t, json.Unmarshal(data, &input))
			prepared, err := jsonlogic.Prepare(rule)
			assert.NoError(t, err)
			result, err := prepared.Apply(input)
			assert.NoError(t, err)
			assert.Equal(t, tc.expected == `true`, result)
		})
	}
}
