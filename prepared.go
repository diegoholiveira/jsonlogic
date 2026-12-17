package jsonlogic

// node is an operator call that Prepare unpacked from its single-key map. The operator
// is still looked up by name when evaluated, so AddOperator affects prepared rules.
type node struct {
	operator string
	values   any
}

// stringSet is a list of strings that Prepare indexed for "in".
type stringSet struct {
	list  []any
	items map[string]struct{}
}

func newStringSet(value any) (*stringSet, bool) {
	list, ok := value.([]any)
	if !ok || len(list) == 0 {
		return nil, false
	}

	items := make(map[string]struct{}, len(list))
	for _, item := range list {
		s, ok := item.(string)
		if !ok {
			return nil, false
		}
		items[s] = struct{}{}
	}

	return &stringSet{list: list, items: items}, true
}

func (s *stringSet) contains(item string) bool {
	_, found := s.items[item]
	return found
}

// optimize replaces the operator calls of a rule with nodes. It only goes into values
// that are always evaluated: anything that can be returned or inspected as plain data,
// such as a map with many keys or the arguments of "filter", must stay as it is.
func optimize(rule any) any {
	var o optimizer
	return o.optimize(rule)
}

// optimizer implements optimize. With copy, it returns a copy of the rule, which does not share memory with its
// input, and err is the first unsupported type it found: Prepare checks, copies and optimizes a rule in one walk.
type optimizer struct {
	copy bool
	err  error
}

func (o *optimizer) optimize(rule any) any {
	switch r := rule.(type) {
	case map[string]any:
		if len(r) != 1 {
			return o.data(rule)
		}
		for operator, values := range r {
			return &node{operator: operator, values: o.optimizeValues(operator, values)}
		}
	case []any:
		out := make([]any, len(r))
		for i, value := range r {
			out[i] = o.optimize(value)
		}
		return out
	}

	return o.data(rule)
}

// data returns a value that optimize leaves as it is.
func (o *optimizer) data(value any) any {
	if !o.copy {
		return value
	}
	if err := scanForUnsupportedTypes(value); err != nil && o.err == nil {
		o.err = err
	}
	return deepCopyAny(value)
}

// optimizeValues optimizes the arguments of an operator, if that is safe. Every operator
// listed here must only use its arguments through parseValues, so that it never sees a
// node or a stringSet. AddOperator does the same for the operators it replaces. The
// arguments of custom operators are left alone out of caution.
func (o *optimizer) optimizeValues(operator string, values any) any {
	list, isList := values.([]any)

	switch operator {
	case "and", "or", "if", "?:":
		// A single argument without a list is rare, so it is not optimized.
		if !isList {
			return o.data(values)
		}
	case "in":
		// _in is the only operator that receives a stringSet.
		if isList && len(list) == 2 {
			if set, ok := newStringSet(list[1]); ok {
				if o.copy {
					set.list = append([]any(nil), set.list...)
				}
				return []any{o.optimize(list[0]), set}
			}
		}
	case "!", "!!", "==", "!=", "===", "!==", "<", "<=", ">", ">=",
		"+", "-", "*", "/", "%", "min", "max", "abs",
		"var", "missing", "missing_some", "set", "cat", "substr", "merge",
		"contains_all", "contains_any", "contains_none":
	default:
		return o.data(values)
	}

	return o.optimize(values)
}
