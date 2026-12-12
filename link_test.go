package jsonlogic

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// assertPrepared checks that a prepared rule gives the expected result, which is also the one of ApplyInterface.
func assertPrepared(t *testing.T, rule, data, want string) {
	t.Helper()
	decodedRule, decodedData := decode(t, rule), decode(t, data)
	require.True(t, assertSameAsApplyInterface(t, decodedRule, decodedData))

	prepared, err := Prepare(decodedRule)
	require.NoError(t, err)
	got, err := prepared.Apply(decodedData)
	require.NoError(t, err)
	gotJSON, err := json.Marshal(got)
	require.NoError(t, err)
	assert.JSONEq(t, want, string(gotJSON))
}

// A var in the condition of "filter", "all", "some" or "none" only reads the item when its path in the rule is "" or
// starts with ".". A path that a constant call computes is not such a string, even when the call gives one, so the
// var reads the outer data when the item does not have it. Prepare computes constant calls, which must not change that.
func TestPreparedVarPathsComputedByAConstantCallMayReadTheOuterData(t *testing.T) {
	tests := []struct{ rule, data, want string }{
		{`{"filter":[[{"b":0},{"c":2}],{"var":{"cat":[".","b"]}}]}`, `{"b":true}`, `[{"c":2}]`},
		{`{"filter":[[{"b":0},{"c":2}],{"var":".b"}]}`, `{"b":true}`, `[]`},
		{`{"filter":[[0,1,2],{"var":{"cat":["",""]}}]}`, `{"b":true}`, `[1,2]`},
		{`{"filter":[[0,1,2],{"var":{"if":[true,"","x"]}}]}`, `{"b":true}`, `[1,2]`},
		{`{"all":[[0,1,2],{"var":{"cat":["",""]}}]}`, `{"b":true}`, `false`},
		{`{"none":[[0,0],{"var":{"cat":["",""]}}]}`, `{"b":true}`, `true`},
		{`{"some":[[0,1,2],{"var":{"cat":[".","c"]}}]}`, `{"c":false}`, `false`},
		{`{"some":[[0,1,2],{"var":{"cat":[".","c"]}}]}`, `{"c":true}`, `true`},
	}
	for _, tt := range tests {
		t.Run(tt.rule+" "+tt.data, func(t *testing.T) {
			assertPrepared(t, tt.rule, tt.data, tt.want)
		})
	}
}

// Linking parses the path of a var once, so it has its own lookup.
func TestPreparedVarPaths(t *testing.T) {
	tests := []struct{ name, rule, data, want string }{
		{"null in the item", `{"filter":[{"var":"l"},{"var":"ok"}]}`, `{"ok":true,"l":[{"ok":null},{}]}`, `[{}]`},
		{"nested path", `{"filter":[{"var":"l"},{"var":"a.b"}]}`, `{"a":{"b":1},"l":[{"a":{"b":0}},{"a":{}}]}`, `[{"a":{}}]`},
		{
			"item around", `{"filter":[{"var":"l"},{"some":[{"var":"v"},{">":[{"var":""},{"var":"min"}]}]}]}`,
			`{"min":0,"l":[{"min":5,"v":[1]},{"v":[1]}]}`, `[{"v":[1]}]`,
		},
		{"length of the outer list", `{"some":[{"var":""},{"var":"length"}]}`, `[{"n":1}]`, `false`},
		{"length of a list of the outer data", `{"some":[[0],{"==":[{"var":"v.length"},2]}]}`, `{"v":[1,2]}`, `true`},
		{"length of an item", `{"filter":[{"var":""},{">":[{"var":"length"},1]}]}`, `["a","bc"]`, `["bc"]`},
		{"character", `{"var":"s.1"}`, `{"s":"a👍"}`, `"👍"`},
		{"outer text", `{"some":[[1],{"var":"0"}]}`, `"abc"`, `false`},
		{"number", `{"var":1}`, `[5,6]`, `6`},
		{"not a position", `{"cat":[{"var":"l.01"},{"var":"l.1e0"},{"var":"l.-1"}]}`, `{"l":[1,2]}`, `""`},
		{"key that looks like a position", `{"var":"o.01"}`, `{"o":{"01":3}}`, `3`},
		{"empty parts", `{"var":"a..b."}`, `{"a":{"b":4}}`, `4`},
		{"default value", `{"filter":[{"var":"l"},{"==":[{"var":["x",9]},9]}]}`, `{"l":[{},{"x":1}]}`, `[{}]`},
		{"no data", `{"var":"a"}`, `null`, `null`},
		{"object in a list of the rule", `{"map":[[{"k":{"var":"a"}}],{"var":"k"}]}`, `{"a":1}`, `[{"var":"a"}]`},
		{"rule in a list of the rule", `{"filter":[[{"var":"a"},0],{"var":""}]}`, `{"a":1}`, `[1]`},
		{"sign of a computed zero", `{"<":[{"/":[1,{"*":[0,-1]}]},{"var":"n"}]}`, `{"n":0}`, `true`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertPrepared(t, tt.rule, tt.data, tt.want)
		})
	}
}
