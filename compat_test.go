package jsonlogic_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	jsonlogic "github.com/diegoholiveira/jsonlogic/v3"
)

// notANumber is the expected result of a rule that gives NaN or Infinity, which JSON
// cannot represent: ApplyRaw returns an error.
const notANumber = "not a number"

// jsCase is a rule whose expected result is the one json-logic-js 2.0.5 gives.
type jsCase struct {
	rule, data, want string
}

// assertLikeJS applies each rule directly and prepared.
func assertLikeJS(t *testing.T, cases []jsCase) {
	t.Helper()
	for _, tt := range cases {
		t.Run(tt.rule+" "+tt.data, func(t *testing.T) {
			var rule, data any
			require.NoError(t, json.Unmarshal([]byte(tt.rule), &rule))
			require.NoError(t, json.Unmarshal([]byte(tt.data), &data))

			prepared, err := jsonlogic.Prepare(rule)
			require.NoError(t, err)
			result, err := prepared.Apply(data)
			require.NoError(t, err)
			preparedOutput, preparedErr := json.Marshal(result)

			output, err := jsonlogic.ApplyRaw(json.RawMessage(tt.rule), json.RawMessage(tt.data))
			if tt.want == notANumber {
				assert.ErrorContains(t, err, "unsupported value")
				assert.ErrorContains(t, preparedErr, "unsupported value")
				return
			}
			require.NoError(t, err)
			require.NoError(t, preparedErr)
			assert.JSONEq(t, tt.want, string(output))
			assert.JSONEq(t, tt.want, string(preparedOutput))
		})
	}
}

func TestStringsConvertToNumbersLikeJS(t *testing.T) {
	assertLikeJS(t, []jsCase{
		{`{"==": [{"var": "x"}, 16]}`, `{"x": "0x10"}`, `true`},
		{`{"==": [{"var": "x"}, 8]}`, `{"x": "0o10"}`, `true`},
		{`{"==": [{"var": "x"}, 2]}`, `{"x": " 0b10 "}`, `true`},
		{`{"-": [{"var": "x"}, 1]}`, `{"x": "-0x10"}`, notANumber},
		{`{">": [{"var": "x"}, 1]}`, `{"x": "1e999"}`, `true`},
		{`{"<": [{"var": "x"}, 1]}`, `{"x": "-1e999"}`, `true`},
		{`{">": [{"var": "x"}, 1]}`, `{"x": "Infinity"}`, `true`},
		{`{">": [{"var": "x"}, 1]}`, `{"x": "inf"}`, `false`},
		{`{">": [{"var": "x"}, 1]}`, `{"x": "infinity"}`, `false`},
		{`{"==": [{"var": "x"}, 1000]}`, `{"x": "1_000"}`, `false`},
		{`{"==": [{"var": "x"}, 16]}`, `{"x": "0x1p4"}`, `false`},
		{`{"-": [{"var": "x"}, 0]}`, `{"x": ".5"}`, `0.5`},
		{`{"-": [{"var": "x"}, 0]}`, `{"x": "+5."}`, `5`},
	})
}

func TestNumbersConvertToStringsLikeJS(t *testing.T) {
	assertLikeJS(t, []jsCase{
		{`{"cat": [{"var": "x"}, "!"]}`, `{"x": 1e21}`, `"1e+21!"`},
		{`{"cat": [{"var": "x"}, "!"]}`, `{"x": -1.5e300}`, `"-1.5e+300!"`},
		{`{"cat": [{"var": "x"}, "!"]}`, `{"x": 1e-7}`, `"1e-7!"`},
		{`{"cat": [{"var": "x"}, "!"]}`, `{"x": 0.000001}`, `"0.000001!"`},
		{`{"cat": [{"var": "x"}, "!"]}`, `{"x": 123456789012345680000}`, `"123456789012345680000!"`},
		{`{"cat": [{"/": [1, 0]}, "!"]}`, `{}`, `"Infinity!"`},
		{`{"cat": [{"/": [-1, 0]}, "!"]}`, `{}`, `"-Infinity!"`},
		{`{"cat": [{"-": [0]}, "!"]}`, `{}`, `"0!"`},
		{`{"in": [{"var": "x"}, "2e+21"]}`, `{"x": 2e21}`, `true`},
	})
}

func TestListsAndObjectsConvertLikeJS(t *testing.T) {
	assertLikeJS(t, []jsCase{
		{`{"==": [{"var": "x"}, 0]}`, `{"x": []}`, `true`},
		{`{"==": [{"var": "x"}, 5]}`, `{"x": [5]}`, `true`},
		{`{"==": [{"var": "x"}, "1,2"]}`, `{"x": [1, 2]}`, `true`},
		{`{"==": [{"var": "x"}, ""]}`, `{"x": [null]}`, `true`},
		{`{"!=": [{"var": "x"}, false]}`, `{"x": []}`, `false`},
		{`{"==": [{"var": "x"}, "[object Object]"]}`, `{"x": {}}`, `true`},
		{`{"==": [{"var": "x"}, {"var": "y"}]}`, `{"x": [1], "y": [1]}`, `false`},
		{`{"==": [{"var": "x"}, null]}`, `{"x": []}`, `false`},
		{`{"===": [{"var": "x"}, {"var": "y"}]}`, `{"x": [1], "y": [1]}`, `false`},
		{`{"<": [{"var": "x"}, 6]}`, `{"x": [5]}`, `true`},
		{`{"<": [{"var": "x"}, "b"]}`, `{"x": ["a"]}`, `true`},
		{`{"<=": [{"var": "x"}, {"var": "y"}]}`, `{"x": [1], "y": [1]}`, `true`},
		{`{">": [{"var": "x"}, 1]}`, `{"x": [1, 2]}`, `false`},
		{`{"-": [{"var": "x"}, 1]}`, `{"x": ["5"]}`, `4`},
		{`{"%": [{"var": "x"}, 3]}`, `{"x": [5]}`, `2`},
		{`{"-": [{"var": "x"}, 1]}`, `{"x": {}}`, notANumber},
	})
}

func TestListsAndObjectsAreComparedByIdentityLikeJS(t *testing.T) {
	assertLikeJS(t, []jsCase{
		{`{"==": [{"var": "x"}, {"var": "x"}]}`, `{"x": {"a": 1, "b": 2}}`, `true`},
		{`{"===": [{"var": "x"}, {"var": "x"}]}`, `{"x": [1]}`, `true`},
		{`{"!==": [{"var": "x"}, {"var": "x"}]}`, `{"x": [1]}`, `false`},
		{`{"===": [{"var": "x"}, {"var": "y"}]}`, `{"x": {"a": 1}, "y": {"a": 1}}`, `false`},
		{`{"==": [{"var": "x"}, {"var": "y"}]}`, `{"x": [], "y": []}`, `false`},
		{`{"in": [{"var": "x"}, {"var": "list"}]}`, `{"x": {"a": 1}, "list": [{"a": 1}]}`, `false`},
		{`{"in": [{"var": "list.0"}, {"var": "list"}]}`, `{"list": [{"a": 1}]}`, `true`},
		{`{"in": [{"var": "list.0"}, {"var": "list"}]}`, `{"list": [[1, 10]]}`, `true`},
		{`{"in": [{"var": "x"}, {"var": "list"}]}`, `{"x": [5], "list": [[1, 10]]}`, `false`},
		{`{"in": [5, {"var": "list"}]}`, `{"list": [[], [5], [4, 5, 6]]}`, `false`},
	})
}

func TestSingleOperandWithoutAListLikeJS(t *testing.T) {
	assertLikeJS(t, []jsCase{
		{`{"-": {"var": "x"}}`, `{"x": 5}`, `-5`},
		{`{"-": "3"}`, `{}`, `-3`},
		{`{"*": {"var": "x"}}`, `{"x": 5}`, `5`},
		{`{"min": {"var": "x"}}`, `{"x": 5}`, `5`},
		{`{"max": "5"}`, `{}`, `5`},
		{`{"max": {"var": "x"}}`, `{}`, `0`},
		{`{"merge": {"var": "x"}}`, `{}`, `[null]`},
		{`{"merge": {"var": "x"}}`, `{"x": {"a": 1}}`, `[{"a": 1}]`},
		{`{"==": {"var": "x"}}`, `{"x": 5}`, `false`},
		{`{"==": {"var": "x"}}`, `{}`, `true`},
		{`{"!=": 1}`, `{}`, `true`},
		{`{"===": 1}`, `{}`, `false`},
		{`{"<": {"var": "x"}}`, `{"x": 5}`, `false`},
		{`{">=": 5}`, `{}`, `false`},
		{`{"in": "a"}`, `{}`, `false`},
		{`{"substr": {"var": "x"}}`, `{"x": "abc"}`, `"abc"`},
		{`{"%": 5}`, `{}`, notANumber},
	})
}

func TestMissingOperandsLikeJS(t *testing.T) {
	assertLikeJS(t, []jsCase{
		{`{"==": []}`, `{}`, `true`},
		{`{"==": [null]}`, `{}`, `true`},
		{`{"==": [1]}`, `{}`, `false`},
		{`{"===": []}`, `{}`, `true`},
		{`{"===": [null]}`, `{}`, `false`},
		{`{"!==": [1]}`, `{}`, `true`},
		{`{"<": []}`, `{}`, `false`},
		{`{"in": []}`, `{}`, `false`},
		{`{"%": []}`, `{}`, notANumber},
		{`{"%": [5]}`, `{}`, notANumber},
		{`{"substr": ["abc"]}`, `{}`, `"abc"`},
		{`{"substr": []}`, `{}`, `"undefined"`},
	})
}

func TestMinAndMaxWithInvalidNumbersLikeJS(t *testing.T) {
	assertLikeJS(t, []jsCase{
		{`{"max": [1, "abc"]}`, `{}`, notANumber},
		{`{"max": ["abc", 1]}`, `{}`, notANumber},
		{`{"min": [1, {"var": "x"}, 2]}`, `{"x": "5a"}`, notANumber},
		{`{">": [{"max": [10, "abc"]}, 5]}`, `{}`, `false`},
		{`{">": [{"max": [{"/": [1, 0]}, "abc"]}, 5]}`, `{}`, `false`},
		{`{"max": [1, "3", null]}`, `{}`, `3`},
	})
}

func TestComparisonsIgnoreTheFourthOperandLikeJS(t *testing.T) {
	assertLikeJS(t, []jsCase{
		{`{"<": [1, 5, 3, 9]}`, `{}`, `false`},
		{`{"<": [1, 2, 3, 0]}`, `{}`, `true`},
		{`{"<=": [1, 5, 3, 9]}`, `{}`, `false`},
	})
}

func TestLogicOperatorsWithoutAListLikeJS(t *testing.T) {
	assertLikeJS(t, []jsCase{
		{`{"and": {"var": "x"}}`, `{"x": 1}`, `1`},
		{`{"and": {"var": "x"}}`, `{"x": [1, 2]}`, `[1, 2]`},
		{`{"or": {"var": "x"}}`, `{}`, `null`},
		{`{"or": "a"}`, `{}`, `"a"`},
		{`{"if": {"var": "x"}}`, `{"x": "yes"}`, `"yes"`},
		{`{"?:": {"==": [1, 1]}}`, `{}`, `true`},
		{`{"filter": [{"var": "l"}, {"and": {"var": ""}}]}`, `{"l": [0, 1]}`, `[1]`},
	})
}

func TestNegationOfListsLikeJS(t *testing.T) {
	assertLikeJS(t, []jsCase{
		{`{"!": {"var": "x"}}`, `{"x": [0]}`, `false`},
		{`{"!!": {"var": "x"}}`, `{"x": [false, 1]}`, `true`},
		{`{"!": {"var": "x"}}`, `{"x": []}`, `true`},
		{`{"!": [{"var": "x"}]}`, `{"x": [0]}`, `false`},
		{`{"!": [0]}`, `{}`, `true`},
		{`{"!": []}`, `{}`, `true`},
		{`{"!": {"filter": [[0, 1], {"==": [{"var": ""}, 0]}]}}`, `{}`, `false`},
	})
}

func TestListOperatorsWithOtherValuesLikeJS(t *testing.T) {
	cases := []jsCase{}
	want := map[string]string{"filter": `[]`, "map": `[]`, "all": `false`, "some": `false`, "none": `true`}
	for operator, result := range want {
		for _, data := range []string{`{}`, `{"l": null}`, `{"l": 1}`, `{"l": true}`, `{"l": "abc"}`, `{"l": {"a": 1}}`} {
			cases = append(cases, jsCase{`{"` + operator + `": [{"var": "l"}, {"var": "a"}]}`, data, result})
		}
		for _, rule := range []string{`[]`, `[5]`, `5`, `null`, `{"var": "l"}`} {
			cases = append(cases, jsCase{`{"` + operator + `": ` + rule + `}`, `{"l": 1}`, result})
		}
	}
	assertLikeJS(t, cases)
}

func TestListOperatorsWithoutAConditionLikeJS(t *testing.T) {
	assertLikeJS(t, []jsCase{
		{`{"filter": [[1, 2]]}`, `{}`, `[]`},
		{`{"map": [[1, 2]]}`, `{}`, `[null, null]`},
		{`{"all": [[1, 2]]}`, `{}`, `false`},
		{`{"some": [[1, 2]]}`, `{}`, `false`},
		{`{"none": [[1, 2]]}`, `{}`, `true`},
	})
}

func TestConstantConditionsLikeJS(t *testing.T) {
	assertLikeJS(t, []jsCase{
		{`{"all": [[1, 2], true]}`, `{}`, `true`},
		{`{"some": [[1, 2], false]}`, `{}`, `false`},
		{`{"none": [[1, 2], 0]}`, `{}`, `true`},
		{`{"some": [[1, 2], [1]]}`, `{}`, `true`},
		{`{"filter": [[1, 2], "yes"]}`, `{}`, `[1, 2]`},
	})
}

func TestListsInTheRuleAreEvaluatedLikeJS(t *testing.T) {
	assertLikeJS(t, []jsCase{
		{`{"map": [[{"var": "a"}, 2], {"*": [{"var": ""}, 2]}]}`, `{"a": 1}`, `[2, 4]`},
		{`{"filter": [[{"var": "a"}, {"var": "b"}], {"var": ""}]}`, `{"a": 1, "b": 0}`, `[1]`},
		{`{"some": [[{"var": "a"}], {"==": [{"var": ""}, 1]}]}`, `{"a": 1}`, `true`},
		{`{"map": [[[{"var": "a"}]], {"var": "0"}]}`, `{"a": 1}`, `[1]`},
		{`{"map": [[{"a": 1, "b": 2}], {"var": "b"}]}`, `{}`, `[2]`},
	})
}

// json-logic-js fails here, since x is not an operator. The objects have always been data.
func TestObjectsInAListOfTheRuleMayHaveOneKey(t *testing.T) {
	output, err := jsonlogic.ApplyRaw(json.RawMessage(`{"map": [[{"x": 1}, [{"x": 2}]], {"var": ""}]}`), nil)
	require.NoError(t, err)
	assert.JSONEq(t, `[{"x": 1}, [{"x": 2}]]`, string(output))
}

func TestReduceAccumulatorLikeJS(t *testing.T) {
	assertLikeJS(t, []jsCase{
		{`{"reduce": [{"var": "l"}, {"merge": [{"var": "accumulator"}, {"var": "current"}]}, []]}`, `{"l": [[1], [2]]}`, `[1, 2]`},
		{`{"reduce": [{"var": "l"}, {"+": [{"var": "current"}, {"var": "accumulator"}]}, "0"]}`, `{"l": [1, 2]}`, `3`},
		{`{"reduce": [{"var": "l"}, {"var": "current"}, null]}`, `{"l": [1, "a"]}`, `"a"`},
		{`{"reduce": [{"var": "l"}, {"var": "current"}, 0]}`, `{"l": [1, "a"]}`, `"a"`},
		{`{"reduce": [{"var": "l"}, {"var": "current"}, {"var": "init"}]}`, `{"l": [], "init": {"a": 1}}`, `{"a": 1}`},
		{`{"reduce": [{"var": "l"}, {"or": [{"var": "current"}, {"var": "accumulator"}]}, false]}`, `{"l": [0, "x"]}`, `"x"`},
		{`{"reduce": [{"var": "l"}, 7, 0]}`, `{"l": [1]}`, `7`},
		{`{"reduce": [{"var": "l"}, {"var": "current"}]}`, `{"l": [1, 2]}`, `2`},
		{`{"reduce": [{"var": "l"}]}`, `{"l": [1, 2]}`, `null`},
		{`{"reduce": [{"var": "l"}, {"var": "valueType"}, 0]}`, `{"l": [1]}`, `null`},
	})
}

func TestReduceItemsLikeJS(t *testing.T) {
	assertLikeJS(t, []jsCase{
		{`{"reduce": [{"var": "l"}, {"cat": [{"var": "accumulator"}, "x"]}, ""]}`, `{"l": [1, null, 2]}`, `"xxx"`},
		{`{"reduce": [{"var": "l"}, {"var": "current"}, 0]}`, `{"l": [1, null]}`, `null`},
		{`{"reduce": [{"var": "l"}, {"var": "current"}, 100]}`, `{}`, `100`},
		{`{"reduce": [{"var": "l"}, {"var": "current"}, "a"]}`, `{"l": "bc"}`, `"a"`},
		{`{"reduce": [{"var": "l"}, {"var": "current"}]}`, `{"l": 5}`, `null`},
		{`{"reduce": []}`, `{}`, `null`},
	})
}

func TestVarInAConditionReadsTheItemLikeJS(t *testing.T) {
	assertLikeJS(t, []jsCase{
		{`{"filter": [{"var": "l"}, {"==": [{"var": ["status", "none"]}, "on"]}]}`, `{"l": [{"status": "on"}, {}]}`, `[{"status": "on"}]`},
		{`{"all": [{"var": "l"}, {"var": ["ok", false]}]}`, `{"l": [{"ok": true}]}`, `true`},
		{`{"some": [{"var": "l"}, {"==": [{"var": ["n", 5]}, 5]}]}`, `{"l": [{}]}`, `true`},
		{`{"filter": [{"var": "l"}, {">": [{"var": [""]}, 1]}]}`, `{"l": [1, 2]}`, `[2]`},
		{`{"none": [{"var": "l"}, {"var": []}]}`, `{"l": [0]}`, `true`},
	})
}

func TestVarDefaultLikeJS(t *testing.T) {
	assertLikeJS(t, []jsCase{
		{`{"var": ["x", "default"]}`, `{"x": null}`, `null`},
		{`{"var": ["x.y", "default"]}`, `{"x": {"y": null}}`, `null`},
		{`{"var": ["x.y", "default"]}`, `{"x": null}`, `"default"`},
		{`{"var": ["l.0", "default"]}`, `{"l": [null]}`, `null`},
		{`{"var": ["l.1", "default"]}`, `{"l": [null]}`, `"default"`},
		{`{"var": ["y", "default"]}`, `{"x": null}`, `"default"`},
		{`{"var": ["y", "default", "ignored"]}`, `{}`, `"default"`},
		{`{"var": ["y", "default"]}`, `null`, `"default"`},
	})
}

func TestVarPathThatIsNotAStringLikeJS(t *testing.T) {
	assertLikeJS(t, []jsCase{
		{`{"var": null}`, `{"a": 1}`, `{"a": 1}`},
		{`{"var": [null]}`, `{"a": 1}`, `{"a": 1}`},
		{`{"var": {"var": "missing"}}`, `{"a": 1}`, `{"a": 1}`},
		{`{"var": true}`, `{"true": 1}`, `1`},
		{`{"var": [false, "default"]}`, `{}`, `"default"`},
		{`{"var": {}}`, `{"a": 1}`, `null`},
		{`{"some": [{"var": "l"}, {"==": [{"var": null}, 2]}]}`, `{"l": [1, 2]}`, `true`},
		{`{"filter": [{"var": "l"}, {">": [{"var": [null]}, 1]}]}`, `{"l": [1, 2]}`, `[2]`},
		{`{"map": [{"var": "l"}, {"var": null}]}`, `{"l": [{"a": 1}]}`, `[{"a": 1}]`},
	})
}

func TestVarInListsAndStringsLikeJS(t *testing.T) {
	assertLikeJS(t, []jsCase{
		{`{"var": "l.length"}`, `{"l": [1, 2, 3]}`, `3`},
		{`{"var": "s.length"}`, `{"s": "abc"}`, `3`},
		{`{"filter": [{"var": "l"}, {">": [{"var": "length"}, 1]}]}`, `{"l": ["a", "bc"]}`, `["bc"]`},
		{`{"var": "length"}`, `{"length": 5}`, `5`},
		{`{"var": "o.length"}`, `{"o": {}}`, `null`},
		{`{"var": "s.1"}`, `{"s": "abc"}`, `"b"`},
		{`{"var": ["s.3", "default"]}`, `{"s": "abc"}`, `"default"`},
		{`{"var": 0}`, `"abc"`, `"a"`},
		{`{"var": "l.01"}`, `{"l": [1, 2]}`, `null`},
		{`{"var": ["l.1e0", "default"]}`, `{"l": [1, 2]}`, `"default"`},
		{`{"var": "l.-1"}`, `{"l": [1, 2]}`, `null`},
	})
}

func TestMissingLikeJS(t *testing.T) {
	assertLikeJS(t, []jsCase{
		{`{"missing": 5}`, `{}`, `[5]`},
		{`{"missing": [true, "a"]}`, `{"a": 1}`, `[true]`},
		{`{"missing": [["a", "b"]]}`, `{"a": 1}`, `["b"]`},
		{`{"missing": [["a", "b"], "c"]}`, `{"a": 1}`, `["b"]`},
		{`{"missing": null}`, `{"a": 1}`, `[]`},
		{`{"missing": [{"var": "x"}]}`, `{"x": ["a"]}`, `["a"]`},
		{`{"missing_some": [1.5, ["a", "b", "c"]]}`, `{"a": 1}`, `["b", "c"]`},
		{`{"missing_some": ["abc", ["a", "b"]]}`, `{"a": 1}`, `["b"]`},
		{`{"missing_some": [1, "a"]}`, `{}`, `["a"]`},
		{`{"missing_some": [1, "a"]}`, `{"a": 1}`, `[]`},
	})
}

func TestInAnEmptyStringLikeJS(t *testing.T) {
	assertLikeJS(t, []jsCase{
		{`{"in": ["", ""]}`, `{}`, `false`},
		{`{"in": [{"var": "x"}, {"var": "y"}]}`, `{"x": [], "y": ""}`, `false`},
		{`{"in": ["", "a"]}`, `{}`, `true`},
	})
}

func TestSubstrOfNullLikeJS(t *testing.T) {
	assertLikeJS(t, []jsCase{
		{`{"substr": [null, 0]}`, `{}`, `"null"`},
		{`{"substr": [{"var": "x"}, 1, 2]}`, `{}`, `"ul"`},
		{`{"substr": [{"var": "x"}, 0]}`, `{"x": ""}`, `""`},
	})
}

func TestLogReturnsItsValueLikeJS(t *testing.T) {
	log.SetOutput(io.Discard)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	assertLikeJS(t, []jsCase{
		{`{"log": "a"}`, `{}`, `"a"`},
		{`{"log": [{"var": "x"}, 2]}`, `{"x": {"a": 1}}`, `{"a": 1}`},
		{`{"if": [{"log": {"var": "x"}}, "yes", "no"]}`, `{"x": 0}`, `"no"`},
		{`{"log": {"var": "x"}}`, `{"x": [1, 2]}`, `[1, 2]`},
		{`{"log": []}`, `{}`, `null`},
	})
}

func TestLogWritesItsValueAsJSON(t *testing.T) {
	var output bytes.Buffer
	log.SetOutput(&output)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	_, err := jsonlogic.ApplyRaw(json.RawMessage(`{"log": {"var": "x"}}`), json.RawMessage(`{"x": {"a": [1, null]}}`))
	require.NoError(t, err)
	assert.Contains(t, output.String(), `jsonlogic: {"a":[1,null]}`)
	assert.True(t, jsonlogic.IsValid(strings.NewReader(`{"log": "a"}`)))
}

// These differences with json-logic-js are kept on purpose and listed in the readme.
func TestKnownDifferencesWithJS(t *testing.T) {
	tests := []struct {
		name, rule, data, want, js string
	}{
		{"outer data", `{"filter": [{"var": "l"}, {"==": [{"var": ""}, {"var": "x"}]}]}`, `{"x": 1, "l": [1, 2]}`, `[1]`, `[]`},
		{"leading dot", `{"filter": [{"var": "l"}, {"var": ".ok"}]}`, `{"l": [{"ok": true}]}`, `[{"ok": true}]`, `[]`},
		{"empty object", `{"!!": [{}]}`, `{}`, `false`, `true`},
		{"many subtrahends", `{"-": [8, 2, 2]}`, `{}`, `4`, `6`},
		{"many divisors", `{"/": [8, 2, 2]}`, `{}`, `2`, `4`},
		{"sum of null and booleans", `{"+": [1, null, true]}`, `{}`, `2`, `null`},
		{"list of operands", `{"min": {"var": "l"}}`, `{"l": [3, 1, 2]}`, `1`, `null`},
		{"range", `{"in": [2, [[1, 3]]]}`, `{}`, `true`, `false`},
		{"between with >", `{">": [10, 5, 7]}`, `{}`, `false`, `true`},
		{"min without operands", `{"min": []}`, `{}`, `null`, `null`},
		{"empty list", `{"==": [{"var": "l"}, {"var": "l"}]}`, `{"l": []}`, `false`, `true`},
		{"one key in missing_some", `{"missing_some": [1, "name"]}`, `{}`, `["name"]`, `[]`},
		{"empty list as a path", `{"var": [{"var": "x"}]}`, `{"x": []}`, `{"x": []}`, `null`},
		{"characters", `{"substr": ["👍ab", 1]}`, `{}`, `"ab"`, `"\udc4dab"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, err := jsonlogic.ApplyRaw(json.RawMessage(tt.rule), json.RawMessage(tt.data))
			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(output), "json-logic-js gives %s", tt.js)
		})
	}
}

// JSON.stringify writes -0 as 0. assert.JSONEq cannot tell them apart, so this compares the
// output itself.
func TestArithmeticDoesNotGiveNegativeZeroLikeJS(t *testing.T) {
	tests := []struct{ rule, data string }{
		{`{"-": 0}`, `{}`},
		{`{"-": [0]}`, `{}`},
		{`{"-": [null]}`, `{}`},
		{`{"-": {"var": "a"}}`, `{"a": 0}`},
		{`{"-": ["-0", 0]}`, `{}`},
		{`{"*": [0, -1]}`, `{}`},
		{`{"*": ["-0", 1]}`, `{}`},
		{`{"+": "-0"}`, `{}`},
		{`{"/": [0, -5]}`, `{}`},
		{`{"%": [-4, 2]}`, `{}`},
		{`{"+": ["-0"]}`, `{}`},
		{`{"max": ["-0"]}`, `{}`},
		{`{"min": [0, "-0"]}`, `{}`},
		{`{"map": [[0, 0], {"*": [{"var": ""}, -1]}]}`, `{}`},
	}
	for _, tt := range tests {
		t.Run(tt.rule, func(t *testing.T) {
			want := "0"
			if strings.Contains(tt.rule, "map") {
				want = "[0,0]"
			}

			output, err := jsonlogic.ApplyRaw(json.RawMessage(tt.rule), json.RawMessage(tt.data))
			require.NoError(t, err)
			assert.Equal(t, want, string(output))
		})
	}
}

func TestNegativeZeroKeepsItsSignInsideARuleLikeJS(t *testing.T) {
	assertLikeJS(t, []jsCase{
		{`{"if": [{">": [{"/": [10, {"*": [-1, {"var": "n"}]}]}, 5]}, "high", "low"]}`, `{"n": 0}`, `"low"`},
		{`{"<": [{"/": [1, {"-": [0]}]}, 0]}`, `{}`, `true`},
		{`{"<": [{"/": [1, {"%": [-4, 2]}]}, 0]}`, `{}`, `true`},
		{`{"<": [{"/": [1, {"max": ["-0"]}]}, 0]}`, `{}`, `true`},
		{`{"cat": [{"-": [0]}]}`, `{}`, `"0"`},
	})
}

func TestNegativeZeroInTheOutput(t *testing.T) {
	rule := `{"merge": [{"var": ""}, {"-": [0]}]}`
	data := `[-0, {"a": [-0.0], "b": 1}]`

	output, err := jsonlogic.ApplyRaw(json.RawMessage(rule), json.RawMessage(data))
	require.NoError(t, err)
	assert.Equal(t, `[0,{"a":[0],"b":1},0]`, string(output))

	var buffer bytes.Buffer
	require.NoError(t, jsonlogic.Apply(strings.NewReader(rule), strings.NewReader(data), &buffer))
	assert.Equal(t, `[0,{"a":[0],"b":1},0]`+"\n", buffer.String())

	// A number returned to Go has no sign either, so it can be written as JSON.
	negate := map[string]any{"-": []any{float64(0)}}
	result, err := jsonlogic.ApplyInterface(negate, nil)
	require.NoError(t, err)
	assert.False(t, math.Signbit(result.(float64)))

	prepared, err := jsonlogic.Prepare(negate)
	require.NoError(t, err)
	result, err = prepared.Apply(nil)
	require.NoError(t, err)
	assert.False(t, math.Signbit(result.(float64)))
}

func TestConditionsDoNotReadTheLengthOfTheOuterListLikeJS(t *testing.T) {
	assertLikeJS(t, []jsCase{
		{`{"some": [{"var": ""}, {">": [{"var": "length"}, 1]}]}`, `[{"name": "a"}, {"name": "b"}]`, `false`},
		{`{"filter": [{"var": ""}, {"==": [{"var": "length"}, 5]}]}`, `[{"length": 5}, {"length": 7}]`, `[{"length": 5}]`},
		{`{"filter": [{"var": ""}, {"==": [{"var": ["length", "none"]}, "none"]}]}`, `[{"name": "a"}]`, `[{"name": "a"}]`},
		{`{"some": [[1, 2], {"var": "0"}]}`, `"abc"`, `false`},
		{`{"some": [[1, 2], {"var": "length"}]}`, `"abc"`, `false`},
	})
}

// reduce can nest a list once for each item. Go cannot recover from a stack overflow, so this
// must give an error before that. JavaScript throws a RangeError.
func TestTooManyNestedLevelsGiveAnError(t *testing.T) {
	items := make([]any, 200_000)
	for i := range items {
		items[i] = float64(0)
	}
	data, err := json.Marshal(items)
	require.NoError(t, err)

	for _, rule := range []string{
		`{"reduce": [{"var": ""}, [{"var": "accumulator"}], 0]}`,
		`{"reduce": [{"var": ""}, {"var": ""}, 0]}`,
		`{"==": ["x", {"reduce": [{"var": ""}, [{"var": "accumulator"}], 0]}]}`,
		`{"set": [{"reduce": [{"var": ""}, {"var": ""}, 0]}, "a", 1]}`,
	} {
		t.Run(rule, func(t *testing.T) {
			_, err := jsonlogic.ApplyRaw(json.RawMessage(rule), data)
			assert.EqualError(t, err, "jsonlogic: the value has too many nested levels")
		})
	}

	nested := strings.Repeat("[", 9_000) + strings.Repeat("]", 9_000)
	output, err := jsonlogic.ApplyRaw(json.RawMessage(`{"var": ""}`), json.RawMessage(nested))
	require.NoError(t, err)
	assert.Equal(t, nested, string(output))
}

func TestStrictEqualityOfOtherGoTypes(t *testing.T) {
	jsonlogic.AddOperator("compat_strings", func(values, data any) any { return []string{"a"} })
	list := map[string]any{"compat_strings": nil}

	for operator, want := range map[string]any{"===": false, "!==": true} {
		result, err := jsonlogic.ApplyInterface(map[string]any{operator: []any{list, list}}, nil)
		require.NoError(t, err)
		assert.Equal(t, want, result)
	}

	result, err := jsonlogic.ApplyInterface(map[string]any{"in": []any{list, map[string]any{"merge": []any{list}}}}, nil)
	require.NoError(t, err)
	assert.Equal(t, false, result)
}

func TestSubstrLengthLikeJS(t *testing.T) {
	assertLikeJS(t, []jsCase{
		{`{"substr": ["abcdef", 1, 2, 9]}`, `{}`, `"bc"`},
		{`{"substr": ["hello", 0, -0.5]}`, `{}`, `"hell"`},
		{`{"substr": ["hello", 1, -1.5]}`, `{}`, `"el"`},
		{`{"substr": ["hello", 1, -4]}`, `{}`, `""`},
		{`{"substr": ["hello", 1, -3.5]}`, `{}`, `""`},
		{`{"substr": ["hello", 1, 2.9]}`, `{}`, `"el"`},
		{`{"substr": ["hello", 1, "x"]}`, `{}`, `""`},
	})
}

// The outer data has a key with the same name as a key of the items.
func TestVarReadsTheItemBeforeTheOuterDataLikeJS(t *testing.T) {
	assertLikeJS(t, []jsCase{
		{`{"filter": [{"var": "l"}, {"==": [{"var": "active"}, true]}]}`, `{"active": true, "l": [{"active": true}, {"active": false}]}`, `[{"active": true}]`},
		{`{"all": [{"var": "l"}, {">": [{"var": "price"}, 10]}]}`, `{"price": 50, "l": [{"price": 1}]}`, `false`},
		{`{"some": [{"var": "l"}, {">": [{"var": "price"}, 10]}]}`, `{"price": 5, "l": [{"price": 100}]}`, `true`},
		{`{"none": [{"var": "l"}, {"==": [{"var": "id"}, 1]}]}`, `{"id": 1, "l": [{"id": 2}]}`, `true`},
		{`{"filter": [{"var": "l"}, {"var": "a.b"}]}`, `{"a": {"b": 1}, "l": [{"a": {"b": 0}}]}`, `[]`},
		{`{"filter": [{"var": "l"}, {"var": "active"}]}`, `{"active": true, "l": [{"active": null}]}`, `[]`},
		{`{"filter": [{"var": "l"}, {"var": ["active", true]}]}`, `{"active": true, "l": [{"active": false}]}`, `[]`},
		{`{"filter": [{"var": ""}, {">": [{"var": "length"}, 1]}]}`, `["a", "bc"]`, `["bc"]`},
		{`{"filter": [{"var": "l"}, {"var": {"var": "key"}}]}`, `{"key": "x", "x": true, "l": [{"key": "y", "y": 0}]}`, `[]`},
		{`{"filter": [{"var": "l"}, {"some": [{"var": "tags"}, {"==": [{"var": "n"}, 1]}]}]}`, `{"n": 1, "tags": [{"n": 1}], "l": [{"n": 1, "tags": [{"n": 2}]}]}`, `[]`},
		{`{"filter": [{"var": "l"}, {"reduce": [{"var": "v"}, {"+": [{"var": "current"}, {"var": "accumulator"}]}, 0]}]}`, `{"current": 5, "accumulator": 5, "l": [{"v": [0, 0]}]}`, `[]`},
		{`{"some": [{"var": "l"}, {"in": [2, {"map": [{"var": "v"}, {"var": "x"}]}]}]}`, `{"x": 2, "l": [{"v": [{"x": 1}]}]}`, `false`},
	})
}

// Not in json-logic-js, where a condition only reads the item.
func TestVarReadsTheOuterDataWhenTheItemDoesNotHaveIt(t *testing.T) {
	tests := []struct{ name, rule, data, want string }{
		{"missing in the item", `{"filter": [{"var": "l"}, {"==": [{"var": "id"}, {"var": "wanted"}]}]}`, `{"wanted": 1, "l": [{"id": 1}, {"id": 2}]}`, `[{"id": 1}]`},
		{"item is not an object", `{"all": [{"var": "l"}, {"<": [{"var": ""}, {"var": "max"}]}]}`, `{"max": 5, "l": [1, 2]}`, `true`},
		{"before the default value", `{"filter": [{"var": "l"}, {"==": [{"var": ["x", 9]}, 1]}]}`, `{"x": 1, "l": [{}, {"x": 2}]}`, `[{}]`},
		{"default value", `{"some": [{"var": "l"}, {"==": [{"var": ["x", 9]}, 9]}]}`, `{"l": [{}]}`, `true`},
		{"leading dot", `{"filter": [{"var": "l"}, {"var": ".x"}]}`, `{"x": 1, "l": [{}, {"x": 2}]}`, `[{"x": 2}]`},
		{"list that looks like a rule", `{"filter": [{"var": "l"}, {"in": [{"var": ""}, {"var": "list"}]}]}`, `{"l": ["ab", "c"], "list": [{"cat": ["a", "b"]}, "c"]}`, `["c"]`},
		{
			"nested, from the item around",
			`{"filter": [{"var": "l"}, {"some": [{"var": "v"}, {">": [{"var": ""}, {"var": "min"}]}]}]}`,
			`{"min": 0, "l": [{"min": 5, "v": [1]}, {"min": 0, "v": [1]}]}`, `[{"min": 0, "v": [1]}]`,
		},
		{
			"nested, from the outer data",
			`{"filter": [{"var": "l"}, {"some": [{"var": "v"}, {">": [{"var": ""}, {"var": "min"}]}]}]}`,
			`{"min": 2, "l": [{"v": [1]}, {"v": [3]}]}`, `[{"v": [3]}]`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, err := jsonlogic.ApplyRaw(json.RawMessage(tt.rule), json.RawMessage(tt.data))
			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(output))
		})
	}
}

func TestDataInAConditionIsNotBound(t *testing.T) {
	rule := json.RawMessage(`{"filter": [[1], {"map": [[{"x": {"var": "a"}}], {"var": "x"}]}]}`)
	output, err := jsonlogic.ApplyRaw(rule, json.RawMessage(`{"a": 1}`))
	require.NoError(t, err)
	assert.JSONEq(t, `[1]`, string(output))
}

func TestComputedPathsInAConditionAreEvaluatedOnce(t *testing.T) {
	var lines bytes.Buffer
	log.SetOutput(&lines)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	// Each level used to be evaluated twice: 20 nested paths logged a million lines.
	path := `{"log": "a"}`
	for i := 0; i < 10; i++ {
		path = `{"var": ` + path + `}`
	}

	output, err := jsonlogic.ApplyRaw(json.RawMessage(`{"filter": [[{"a": "a"}], `+path+`]}`), json.RawMessage(`{}`))
	require.NoError(t, err)
	assert.JSONEq(t, `[{"a": "a"}]`, string(output))
	assert.Equal(t, 1, strings.Count(lines.String(), "\n"))
}

func TestAnEmptyListAsAPathInAConditionReadsTheItem(t *testing.T) {
	assertLikeJS(t, []jsCase{
		{`{"filter": [{"var": "l"}, {"var": {"var": "e"}}]}`, `{"e": [], "undefined": false, "l": [1]}`, `[1]`},
	})
}

func TestSolvedVarsDoNotReadTheLengthOfTheOuterList(t *testing.T) {
	rule := `{"some": [{"var": ""}, {">": [{"var": "length"}, 1]}]}`
	solved, err := jsonlogic.GetJsonLogicWithSolvedVars(json.RawMessage(rule), json.RawMessage(`[{"n": 1, "m": 1}, {"n": 2, "m": 2}]`))
	require.NoError(t, err)
	assert.JSONEq(t, `{"some": [{"var": ""}, {">": [{"var": "length"}, 1]}]}`, string(solved))
	solved, err = jsonlogic.GetJsonLogicWithSolvedVars(json.RawMessage(`{"some": [[1, 2], {">": [{"var": "length"}, 1]}]}`), json.RawMessage(`[3, 4]`))
	require.NoError(t, err)
	assert.JSONEq(t, `{"some": [[1, 2], {">": [{"var": "length"}, 1]}]}`, string(solved))
}
