package jsonlogic

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A var in the condition of "filter", "all", "some" or "none" reads the item when its path in the rule is "" or
// starts with ".", and the outer data otherwise. A path that a constant call computes is not such a string, even
// when the call gives one, so the var reads the outer data. Prepare computes constant calls, which must not change
// that.
func TestPreparedVarPathsComputedByAConstantCallReadTheOuterData(t *testing.T) {
	// want is the result of v3.12.0, and empty when it fails: a "some" whose condition binds to false fails, since
	// false is not a rule.
	tests := []struct {
		rule, data, want string
	}{
		{`{"filter":[[{"b":0},{"b":2}],{"var":{"cat":[".","b"]}}]}`, `{"b":true}`, `[{"b":0},{"b":2}]`},
		{`{"filter":[[0,1,2],{"var":{"cat":["",""]}}]}`, `{"b":true}`, `[0,1,2]`},
		{`{"filter":[[0,1,2],{"var":{"if":[true,"","x"]}}]}`, `{"b":true}`, `[0,1,2]`},
		{`{"all":[[0,1,2],{"var":{"cat":["",""]}}]}`, `{"b":true}`, `true`},
		{`{"none":[[0,0],{"var":{"cat":["",""]}}]}`, `{"b":true}`, `false`},
		{`{"some":[[0,1,2],{"var":{"cat":[".","c"]}}]}`, `{"c":false}`, ``},
	}
	for _, tt := range tests {
		t.Run(tt.rule, func(t *testing.T) {
			rule := decode(t, tt.rule)
			data := decode(t, tt.data)
			require.True(t, assertSameAsApplyInterface(t, rule, data))

			prepared, err := Prepare(rule)
			require.NoError(t, err)
			got, err := prepared.Apply(data)
			if tt.want == "" {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			gotJSON, err := json.Marshal(got)
			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(gotJSON))
		})
	}
}
