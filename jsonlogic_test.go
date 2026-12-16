package jsonlogic_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	jsonlogic "github.com/diegoholiveira/jsonlogic/v3"
	"github.com/diegoholiveira/jsonlogic/v3/internal"
)

func TestRulesFromJsonLogic(t *testing.T) {
	suites := map[string][]internal.Test{
		"Official": internal.GetScenariosFromOfficialTestSuite(),
		"Proposed in https://github.com/jwadhams/json-logic/pull/48": internal.GetScenariosFromProposedOfficialTestSuite(),
		"json-logic-js": internal.GetScenariosFromJSONLogicJS(),
	}

	for suiteName, tests := range suites {
		t.Run(suiteName, func(t *testing.T) {
			for _, test := range tests {
				t.Run(fmt.Sprintf("%s_%d", test.Scenario, test.Index), func(t *testing.T) {
					result, err := jsonlogic.ApplyInterface(test.Rule, test.Data)
					if err != nil {
						t.Fatal(err)
					}

					assert.Equal(t, test.Expected, result, "Applying rule %v to data %v", toJSON(test.Rule), toJSON(test.Data))

					prepared, err := jsonlogic.Prepare(test.Rule)
					require.NoError(t, err)
					result, err = prepared.Apply(test.Data)
					require.NoError(t, err)
					assert.Equal(t, test.Expected, result, "Applying prepared rule %v to data %v", toJSON(test.Rule), toJSON(test.Data))
				})
			}
		})
	}
}

func toJSON(val any) string {
	res, err := json.Marshal(val)
	if err != nil {
		panic(err)
	}
	return string(res)
}

func TestDivWithOnlyOneValue(t *testing.T) {
	rule := strings.NewReader(`{"/":[4]}`)
	data := strings.NewReader(`null`)

	var result bytes.Buffer

	err := jsonlogic.Apply(rule, data, &result)
	if err != nil {
		t.Fatal(err)
	}

	assert.JSONEq(t, `4`, result.String())
}

func TestSetAValue(t *testing.T) {
	rule := strings.NewReader(`{
		"map": [
			{"var": "objects"},
			{"set": [
				{"var": ""},
				"age",
				{"+": [{"var": ".age"}, 2]}
			]}
		]
	}`)

	data := strings.NewReader(`{
		"objects": [
			{"age": 100, "location": "north"},
			{"age": 500, "location": "south"}
		]
	}`)

	var result bytes.Buffer
	err := jsonlogic.Apply(rule, data, &result)
	if err != nil {
		t.Fatal(err)
	}

	expected := `[
		{"age": 102, "location": "north"},
		{"age": 502, "location": "south"}
	]`

	assert.JSONEq(t, expected, result.String())
}

func TestLocalContext(t *testing.T) {
	rule := strings.NewReader(`{
		"filter": [
			{"var": "people"},
			{"==": [
				{"var": ".age"},
				{"min": {"map": [
					{"var": "people"},
					{"var": ".age"}
				]}}
			]}
		]
	}`)

	data := strings.NewReader(`{
		"people": [
			{"age":18, "name":"John"},
			{"age":20, "name":"Luke"},
			{"age":18, "name":"Mark"}
		]
	}`)

	var result bytes.Buffer
	err := jsonlogic.Apply(rule, data, &result)
	if err != nil {
		t.Fatal(err)
	}

	expected := `[
		{"age": 18, "name": "John"},
		{"age": 18, "name": "Mark"}
	]`

	assert.JSONEq(t, expected, result.String())
}

func TestMapWithZeroValue(t *testing.T) {
	rule := strings.NewReader(`{
		"filter": [
			{"var": "people"},
			{"==": [
				{"var": ".age"},
				{"min": {"map": [
					{"var": "people"},
					{"var": ".age"}
				]}}
			]}
		]
	}`)

	data := strings.NewReader(`{
		"people": [
			{"age":0, "name":"John"}
		]
	}`)

	var result bytes.Buffer
	err := jsonlogic.Apply(rule, data, &result)
	if err != nil {
		t.Fatal(err)
	}

	expected := `[
		{"age": 0, "name": "John"}
	]`

	assert.JSONEq(t, expected, result.String())
}

func TestListOfRanges(t *testing.T) {
	rule := strings.NewReader(`{
		"filter": [
			{"var": "people"},
			{"in": [
				{"var": ".age"},
				[
					[12, 18],
					[22, 28],
					[32, 38]
				]
			]}
		]
	}`)

	data := strings.NewReader(`{
		"people": [
			{"age":18, "name":"John"},
			{"age":20, "name":"Luke"},
			{"age":18, "name":"Mark"}
		]
	}`)

	var result bytes.Buffer
	err := jsonlogic.Apply(rule, data, &result)
	if err != nil {
		t.Fatal(err)
	}

	expected := `[
		{"age": 18, "name": "John"},
		{"age": 18, "name": "Mark"}
	]`

	assert.JSONEq(t, expected, result.String())
}

func TestSomeWithLists(t *testing.T) {
	rule := strings.NewReader(`{
		"some": [
			[511, 521, 811],
			{"in":[
				{"var":""},
				[1, 2, 3, 511]
			]}
		]
	}`)

	data := strings.NewReader(`{}`)

	var result bytes.Buffer
	err := jsonlogic.Apply(rule, data, &result)
	if err != nil {
		t.Fatal(err)
	}

	assert.JSONEq(t, "true", result.String())
}

func TestAllWithLists(t *testing.T) {
	rule := strings.NewReader(`{
		"all": [
			[511, 521, 811],
			{"in":[
				{"var":""},
				[511, 521, 811, 3]
			]}
		]
	}`)

	data := strings.NewReader("{}")

	var result bytes.Buffer
	err := jsonlogic.Apply(rule, data, &result)
	if err != nil {
		t.Fatal(err)
	}

	assert.JSONEq(t, "true", result.String())
}

func TestAllWithArrayOfMapData(t *testing.T) {
	data := strings.NewReader(`[
		{
		  "P1": "A",
		  "P2":"a"
		},

		{
		  "P1": "B",
		  "P2":"b"
		}
	  ]`)
	rule := strings.NewReader(`
	  {
		"all": [
		  { "var": "" },
		  { "in": [ {"var": "P1"} , ["A","B"]] }
		]
	  }
	`)
	var result bytes.Buffer
	err := jsonlogic.Apply(rule, data, &result)
	if err != nil {
		t.Fatal(err)
	}
	assert.JSONEq(t, "true", result.String())
}

func TestNoneWithLists(t *testing.T) {
	rule := strings.NewReader(`{
		"none": [
			[511, 521, 811],
			{"in":[
				{"var":""},
				[1, 2]
			]}
		]
	}`)

	data := strings.NewReader("{}")

	var result bytes.Buffer
	err := jsonlogic.Apply(rule, data, &result)
	if err != nil {
		t.Fatal(err)
	}

	assert.JSONEq(t, "true", result.String())
}

func TestInOperatorWorksWithMaps(t *testing.T) {
	rule := strings.NewReader(`{
		"some": [
			[511,521,811],
			{"in": [
				{"var": ""},
				{"map": [
					{"var": "my_list"},
					{"var": ".service_id"}
				]}
			]}
		]
	}`)

	data := strings.NewReader(`{
		"my_list": [
			{"service_id": 511},
			{"service_id": 771},
			{"service_id": 521},
			{"service_id": 181}
		]
	}`)

	var result bytes.Buffer
	err := jsonlogic.Apply(rule, data, &result)
	if err != nil {
		t.Fatal(err)
	}

	assert.JSONEq(t, "true", result.String())
}

func TestAbsoluteValue(t *testing.T) {
	rule := strings.NewReader(`{
		"abs": { "var": "test.number" }
	}`)

	data := strings.NewReader(`{
		"test": {
			"number": -2
		}
	}`)

	var result bytes.Buffer
	err := jsonlogic.Apply(rule, data, &result)
	if err != nil {
		t.Fatal(err)
	}

	assert.JSONEq(t, "2", result.String())
}

func TestMergeArrayOfArrays(t *testing.T) {
	rule := strings.NewReader(`{
		"merge": [
			[
				[
					"18800000",
					"18800969"
				]
			],
			[
				[
					"19840000",
					"19840969"
				]
			]
		]
	}`)
	data := strings.NewReader(`{}`)

	expectedResult := "[[\"18800000\",\"18800969\"],[\"19840000\",\"19840969\"]]"

	var result bytes.Buffer
	err := jsonlogic.Apply(rule, data, &result)
	if err != nil {
		t.Fatal(err)
	}

	assert.JSONEq(t, expectedResult, result.String())
}

func TestDataWithDefaultValueWithApplyRaw(t *testing.T) {
	rule := json.RawMessage(`{
		"+": [
			1,
			2
		]
	}`)

	expected := json.RawMessage("3")

	output, err := jsonlogic.ApplyRaw(rule, nil)
	if err != nil {
		t.Fatal(err)
	}

	assert.JSONEq(t, string(expected), string(output))
}

func TestDataWithDefaultValueWithApplyInterface(t *testing.T) {
	rule := map[string]any{
		"+": []any{
			float64(1),
			float64(2),
		},
	}

	expected := float64(3)
	output, err := jsonlogic.ApplyInterface(rule, nil)
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, expected, output.(float64))
}

func TestApplyInterfaceRejectsUnsupportedTypes(t *testing.T) {
	tests := []struct {
		name string
		rule any
		data any
	}{
		{
			name: "int in rule value",
			rule: map[string]any{"+": []any{int(1), float64(2)}},
			data: nil,
		},
		{
			name: "int32 in data",
			rule: map[string]any{"var": "x"},
			data: map[string]any{"x": int32(3)},
		},
		{
			name: "float32 in rule",
			rule: map[string]any{"+": []any{float32(1.5), float64(2)}},
			data: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := jsonlogic.ApplyInterface(tt.rule, tt.data)
			assert.Error(t, err)

			prepared, err := jsonlogic.Prepare(tt.rule)
			if err == nil {
				_, err = prepared.Apply(tt.data)
			}
			assert.Error(t, err)
		})
	}
}

func TestMissingOperators(t *testing.T) {
	rule := map[string]any{
		"sum": []any{
			float64(1),
			float64(2),
		},
	}

	_, err := jsonlogic.ApplyInterface(rule, nil)

	assert.EqualError(t, err, "The operator \"sum\" is not supported")
}

func TestZeroDivision(t *testing.T) {
	logic := strings.NewReader(`{"/":[0,10]}`)
	data := strings.NewReader(`{}`)
	var result bytes.Buffer

	jsonlogic.Apply(logic, data, &result) // nolint:errcheck

	assert.JSONEq(t, `0`, result.String())
}

func TestSliceWithOnlyWithNumbersAsKey(t *testing.T) {
	rule := strings.NewReader(`{"var": "people.0"}`)

	data := strings.NewReader(`{
		"people": [
			{"age":18, "name":"John"},
			{"age":20, "name":"Luke"},
			{"age":18, "name":"Mark"}
		]
	}`)

	var result bytes.Buffer
	err := jsonlogic.Apply(rule, data, &result)
	if err != nil {
		t.Fatal(err)
	}

	expected := `{"age": 18, "name": "John"}`

	assert.JSONEq(t, expected, result.String())
}

func TestMapWithOnlyWithNumbersAsKey(t *testing.T) {
	rule := strings.NewReader(`{"var": "people.103"}`)

	data := strings.NewReader(`{
		"people": {
			"100": {"age":18, "name":"John"},
			"101": {"age":20, "name":"Luke"},
			"103": {"age":18, "name":"Mark"}
		}
	}`)

	var result bytes.Buffer
	err := jsonlogic.Apply(rule, data, &result)
	if err != nil {
		t.Fatal(err)
	}

	expected := `{"age": 18, "name": "Mark"}`

	assert.JSONEq(t, expected, result.String())
}

func TestBetweenIsBiggerEq(t *testing.T) {
	rule := strings.NewReader(`{
		"filter": [
			[1, 2, 3, 4, 5, 6, 7, 8, 9, 10],
			{">=": [8, {"var": ""}, 3]}
		]
	}`)

	data := strings.NewReader(`{}`)

	var result bytes.Buffer
	err := jsonlogic.Apply(rule, data, &result)
	if err != nil {
		t.Fatal(err)
	}

	expected := `[3, 4, 5, 6, 7, 8]`

	assert.JSONEq(t, expected, result.String())
}

func TestBetweenIsBigger(t *testing.T) {
	rule := strings.NewReader(`{
		"filter": [
			[1, 2, 3, 4, 5, 6, 7, 8, 9, 10],
			{">": [8, {"var": ""}, 3]}
		]
	}`)

	data := strings.NewReader(`{}`)

	var result bytes.Buffer
	err := jsonlogic.Apply(rule, data, &result)
	if err != nil {
		t.Fatal(err)
	}

	expected := `[4, 5, 6, 7]`

	assert.JSONEq(t, expected, result.String())
}

func TestUnaryOperation(t *testing.T) {
	logic := strings.NewReader(`{"and":[{"!":{"var":"var_not_in_data"}}]}`)
	data := strings.NewReader(`{"some_key": "value"}`)

	var result bytes.Buffer
	assert.Nil(t, jsonlogic.Apply(logic, data, &result))

	assert.JSONEq(t, `true`, result.String())
}

func TestInOperatorAgainstNil(t *testing.T) {
	rule := strings.NewReader(`{"filter":[{"var": "accounts"},{"and":[{"in":["abc",{"var":"tags.tag-1"}]}]}]}`)
	data := strings.NewReader(`{"accounts":[{"name":"account-1","tags":{"tag-1":"abc"}}, {"name":"account-2","tags":{"tag-2":"xyz"}}]}`)

	var result bytes.Buffer
	err := jsonlogic.Apply(rule, data, &result)
	if err != nil {
		t.Fatal(err)
	}

	expected := `[
		{
			"name": "account-1",
			"tags": {
				"tag-1": "abc"
			}
		}
	]`

	assert.JSONEq(t, expected, result.String())
}

func TestReduceFilterAndContains(t *testing.T) {
	rule := strings.NewReader(`{"reduce":[{"filter":[{"var":"data.level1.level2"},{"==":[{"var":"access"},true]}]},{"or":[{"var":"current.access"},{"var":"accumulator"}]},false]}`)
	data := strings.NewReader(`{"data":{"level1":{"level2":[{"access":true }]}}}}`)

	var result bytes.Buffer
	err := jsonlogic.Apply(rule, data, &result)
	if err != nil {
		t.Fatal(err)
	}

	expected := `true`

	assert.JSONEq(t, expected, result.String())
}

func TestReduceFilterAndNotContains(t *testing.T) {
	rule := strings.NewReader(`{"reduce":[{"filter":[{"var":"data.level1.level2"},{"==":[{"var":"access"},true]}]},{"or":[{"var":"current.access"},{"var":"accumulator"}]},false]}`)
	data := strings.NewReader(`{"data":{"level1":{"level2":[{"access":false }]}}}}`)

	var result bytes.Buffer
	err := jsonlogic.Apply(rule, data, &result)
	if err != nil {
		t.Fatal(err)
	}

	expected := `false`

	assert.JSONEq(t, expected, result.String())
}

func TestReduceWithNullInitialValue(t *testing.T) {
	b := []byte(`{"reduce":[{"filter":[{"var":"data"},{"==":[{"var":""},""]}]},{"cat":[{"var":"current"},{"var":"accumulator"}]},null]}`)

	rule := map[string]any{}
	_ = json.Unmarshal(b, &rule)
	data := map[string]any{
		"data": []any{"str"},
	}

	output, err := jsonlogic.ApplyInterface(rule, data)
	assert.NoError(t, err)
	assert.Nil(t, output)
}

func TestAddOperator(t *testing.T) {
	jsonlogic.AddOperator("strlen", func(values, data any) any {
		v, ok := values.(string)

		if ok {
			return len(v)
		}
		return 0
	})
	logic := strings.NewReader(`{ "strlen": { "var": "foo" } }`)
	data := strings.NewReader(`{"foo": "bar"}`)

	var result bytes.Buffer
	err := jsonlogic.Apply(logic, data, &result)
	if err != nil {
		t.Fatal(err)
	}

	expected := `3`

	assert.JSONEq(t, expected, result.String())
}

func TestInWithOneParam(t *testing.T) {
	rule := strings.NewReader(`{"in": [ "Ringo" ]}`)
	data := strings.NewReader(`null`)

	var result bytes.Buffer

	err := jsonlogic.Apply(rule, data, &result)
	if err != nil {
		t.Fatal(err)
	}

	assert.JSONEq(t, `false`, result.String())
}

func TestEqualWithList(t *testing.T) {
	rule := strings.NewReader(`{"==": [ 2, [3, 2, 1] ]}`)
	data := strings.NewReader(`null`)

	var result bytes.Buffer

	err := jsonlogic.Apply(rule, data, &result)
	if err != nil {
		t.Fatal(err)
	}

	assert.JSONEq(t, `false`, result.String())
}

func TestMinusWithEmptyList(t *testing.T) {
	rule := strings.NewReader(`{"-": []}`)
	data := strings.NewReader(`null`)

	var result bytes.Buffer

	err := jsonlogic.Apply(rule, data, &result)
	if err != nil {
		t.Fatal(err)
	}

	assert.JSONEq(t, `0`, result.String())
}

func TestDivWithEmptyList(t *testing.T) {
	rule := strings.NewReader(`{"/": []}`)
	data := strings.NewReader(`null`)

	var result bytes.Buffer

	err := jsonlogic.Apply(rule, data, &result)
	if err != nil {
		t.Fatal(err)
	}

	assert.JSONEq(t, `0`, result.String())
}

func TestEmptyMinusAndDivReturnFloat64(t *testing.T) {
	for _, operator := range []string{"-", "/"} {
		t.Run(operator, func(t *testing.T) {
			empty := map[string]any{operator: []any{}}

			output, err := jsonlogic.ApplyInterface(empty, nil)
			assert.NoError(t, err)
			assert.Equal(t, float64(0), output)

			output, err = jsonlogic.ApplyInterface(map[string]any{"+": []any{empty, float64(1)}}, nil)
			assert.NoError(t, err)
			assert.Equal(t, float64(1), output)

			output, err = jsonlogic.ApplyInterface(map[string]any{"===": []any{empty, float64(0)}}, nil)
			assert.NoError(t, err)
			assert.Equal(t, true, output)
		})
	}
}

func TestRuleApplyMatchesApplyInterface(t *testing.T) {
	tests := []struct {
		name string
		rule string
		data string
	}{
		{name: "equal", rule: `{"==":[{"var":"a"},"x"]}`, data: `{"a":"x"}`},
		{name: "and", rule: `{"and":[{"<":[{"var":"temp"},110]},{"==":[{"var":"pie.filling"},"apple"]}]}`, data: `{"temp":100,"pie":{"filling":"apple"}}`},
		{name: "in", rule: `{"in":[{"var":"dsp"},["1","2","25"]]}`, data: `{"dsp":"25"}`},
		{name: "map", rule: `{"map":[{"var":"integers"},{"*":[{"var":""},2]}]}`, data: `{"integers":[1,2,3]}`},
		{name: "array rule", rule: `[{"var":"a"},1]`, data: `{"a":"x"}`},
		{name: "missing var", rule: `{"var":["b","default"]}`, data: `{"a":"x"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var rule, data any
			require.NoError(t, json.Unmarshal([]byte(tt.rule), &rule))
			require.NoError(t, json.Unmarshal([]byte(tt.data), &data))

			want, wantErr := jsonlogic.ApplyInterface(rule, data)
			prepared, err := jsonlogic.Prepare(rule)
			require.NoError(t, err)
			for i := 0; i < 2; i++ {
				got, gotErr := prepared.Apply(data)
				assert.Equal(t, wantErr, gotErr)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestPrepareCopiesTheRule(t *testing.T) {
	rule := map[string]any{"==": []any{map[string]any{"var": "a"}, "x"}}
	prepared, err := jsonlogic.Prepare(rule)
	require.NoError(t, err)

	rule["=="].([]any)[1] = int(1)

	got, err := prepared.Apply(map[string]any{"a": "x"})
	require.NoError(t, err)
	assert.Equal(t, true, got)
}

// Prepare leaves these values as they are, so only its copy protects them.
func TestPrepareCopiesValuesThatAreNotOptimized(t *testing.T) {
	args := []any{[]any{float64(1), float64(2)}, map[string]any{"==": []any{map[string]any{"var": ""}, float64(1)}}}
	object := map[string]any{"a": float64(1), "b": float64(2)}
	prepared, err := jsonlogic.Prepare([]any{map[string]any{"filter": args}, object})
	require.NoError(t, err)

	args[1] = false
	object["a"] = "changed"

	got, err := prepared.Apply(nil)
	require.NoError(t, err)
	assert.Equal(t, []any{[]any{float64(1)}, map[string]any{"a": float64(1), "b": float64(2)}}, got)
}

func TestRuleApplyConcurrent(t *testing.T) {
	prepared, err := jsonlogic.Prepare(map[string]any{"and": []any{
		map[string]any{"==": []any{map[string]any{"var": "a"}, "x"}},
		map[string]any{"in": []any{map[string]any{"var": "b"}, []any{"1", "2"}}},
	}})
	require.NoError(t, err)

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				got, err := prepared.Apply(map[string]any{"a": "x", "b": "2"})
				assert.NoError(t, err)
				assert.Equal(t, true, got)
			}
		}()
	}
	wg.Wait()
}
