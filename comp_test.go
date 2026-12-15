package jsonlogic_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	jsonlogic "github.com/diegoholiveira/jsonlogic/v3"
)

func TestHardEqualsWithNonSliceValues(t *testing.T) {
	rule := json.RawMessage(`{
		"===": 42
	}`)

	expected := json.RawMessage("false")

	output, err := jsonlogic.ApplyRaw(rule, nil)
	if err != nil {
		t.Fatal(err)
	}

	assert.JSONEq(t, string(expected), string(output))
}

func TestHardEqualsWithSingleValueInSlice(t *testing.T) {
	rule := json.RawMessage(`{
		"===": [42]
	}`)

	expected := json.RawMessage("false")

	output, err := jsonlogic.ApplyRaw(rule, nil)
	if err != nil {
		t.Fatal(err)
	}

	assert.JSONEq(t, string(expected), string(output))
}

func TestHardEqualsWithNilInParams(t *testing.T) {
	rule := json.RawMessage(`{
		"===": [null, 42]
	}`)

	expected := json.RawMessage("false")

	output, err := jsonlogic.ApplyRaw(rule, nil)
	if err != nil {
		t.Fatal(err)
	}

	assert.JSONEq(t, string(expected), string(output))

	rule = json.RawMessage(`{
		"===": [null, null]
	}`)

	expected = json.RawMessage("true")

	output, err = jsonlogic.ApplyRaw(rule, nil)
	if err != nil {
		t.Fatal(err)
	}

	assert.JSONEq(t, string(expected), string(output))
}

func TestLessThanWithSingleArgument(t *testing.T) {
	rule := json.RawMessage(`{"<": [1]}`)
	output, err := jsonlogic.ApplyRaw(rule, nil)
	assert.NoError(t, err)
	assert.JSONEq(t, `false`, string(output))
}

func TestLessOrEqualThanWithSingleArgument(t *testing.T) {
	rule := json.RawMessage(`{"<=": [1]}`)
	output, err := jsonlogic.ApplyRaw(rule, nil)
	assert.NoError(t, err)
	assert.JSONEq(t, `false`, string(output))
}

func TestGreaterThanWithSingleArgument(t *testing.T) {
	rule := json.RawMessage(`{">": [1]}`)
	output, err := jsonlogic.ApplyRaw(rule, nil)
	assert.NoError(t, err)
	assert.JSONEq(t, `false`, string(output))
}

func TestGreaterOrEqualThanWithSingleArgument(t *testing.T) {
	rule := json.RawMessage(`{">=": [1]}`)
	output, err := jsonlogic.ApplyRaw(rule, nil)
	assert.NoError(t, err)
	assert.JSONEq(t, `false`, string(output))
}

func TestEqualWithSingleArgument(t *testing.T) {
	rule := json.RawMessage(`{"==": [1]}`)
	output, err := jsonlogic.ApplyRaw(rule, nil)
	assert.NoError(t, err)
	assert.JSONEq(t, `false`, string(output))
}

func TestHardEqualsWithDifferentTypes(t *testing.T) {
	rule := json.RawMessage(`{
		"===": ["42", 42]
	}`)

	expected := json.RawMessage("false")

	output, err := jsonlogic.ApplyRaw(rule, nil)
	if err != nil {
		t.Fatal(err)
	}

	assert.JSONEq(t, string(expected), string(output))

	rule = json.RawMessage(`{
		"===": ["42", "43"]
	}`)

	expected = json.RawMessage("false")

	output, err = jsonlogic.ApplyRaw(rule, nil)
	if err != nil {
		t.Fatal(err)
	}

	assert.JSONEq(t, string(expected), string(output))

	rule = json.RawMessage(`{
		"===": ["42", "42"]
	}`)

	expected = json.RawMessage("true")

	output, err = jsonlogic.ApplyRaw(rule, nil)
	if err != nil {
		t.Fatal(err)
	}

	assert.JSONEq(t, string(expected), string(output))
}

func TestLessOrEqualConvertsNullToZero(t *testing.T) {
	// Like json-logic-js, and like < and > here, <= and >= convert null to 0.
	cases := []struct {
		rule     string
		data     string
		expected string
	}{
		{`{"<=": [null, 0]}`, `{}`, `true`},
		{`{">=": [null, 0]}`, `{}`, `true`},
		{`{"<=": [0, null]}`, `{}`, `true`},
		{`{">=": [0, null]}`, `{}`, `true`},
		{`{"<=": [null, false]}`, `{}`, `true`},
		{`{"<=": [null, ""]}`, `{}`, `true`},
		{`{">=": [{"var": "score"}, 0]}`, `{"score": null}`, `true`},
		{`{">=": [{"var": "score"}, 0]}`, `{}`, `true`},
		{`{"<=": [0, {"var": "score"}, 10]}`, `{}`, `true`},
		{`{"<=": [null, -1]}`, `{}`, `false`},
		{`{">=": [null, 1]}`, `{}`, `false`},
		{`{"<=": [null, null]}`, `{}`, `true`},
		{`{"<=": [null, "a"]}`, `{}`, `false`},
		{`{"==": [null, 0]}`, `{}`, `false`},
	}

	for _, tt := range cases {
		t.Run(tt.rule+" "+tt.data, func(t *testing.T) {
			output, err := jsonlogic.ApplyRaw(json.RawMessage(tt.rule), json.RawMessage(tt.data))
			assert.NoError(t, err)
			assert.JSONEq(t, tt.expected, string(output))
		})
	}
}

func TestNumericStringsWithWhitespace(t *testing.T) {
	// Number(" 5") is 5 in JavaScript: whitespace around a number is ignored.
	cases := []struct {
		rule     string
		data     string
		expected string
	}{
		{`{"==": [{"var": "qty"}, 5]}`, `{"qty": " 5"}`, `true`},
		{`{"!=": [{"var": "qty"}, 5]}`, `{"qty": "5\n"}`, `false`},
		{`{"<": [{"var": "qty"}, 10]}`, `{"qty": "5 "}`, `true`},
		{`{">=": [{"var": "qty"}, 5]}`, `{"qty": "\t5"}`, `true`},
		{`{"<": [0, {"var": "qty"}, 10]}`, `{"qty": " 5 "}`, `true`},
		{`{"-": [{"var": "qty"}, 1]}`, `{"qty": " 1.5 "}`, `0.5`},
		{`{"==": [{"var": "qty"}, 15]}`, `{"qty": "1 5"}`, `false`},
	}

	for _, tt := range cases {
		t.Run(tt.rule+" "+tt.data, func(t *testing.T) {
			output, err := jsonlogic.ApplyRaw(json.RawMessage(tt.rule), json.RawMessage(tt.data))
			assert.NoError(t, err)
			assert.JSONEq(t, tt.expected, string(output))
		})
	}
}
