package jsonlogic

import (
	"math"
	"reflect"
	"strings"

	"github.com/diegoholiveira/jsonlogic/v3/internal/javascript"
)

// call is an operator call of a prepared rule, linked to the operator registered under its name when the rule was
// linked. Rule.Apply links the rule again when AddOperator changed the operators, so prepared rules use the new ones.
type call struct {
	operator string
	// values holds the linked arguments.
	values any
	// fn is nil when no operator was registered under the name: it is looked up again when the call is evaluated,
	// since an operator may register it in the meantime.
	fn OperatorFn

	// path is the parsed path of a built-in var whose path is a string or a number of the rule, when hasPath is true.
	path    []pathPart
	hasPath bool

	// bindable is true when bindVars has a var of the call to bind.
	bindable bool
	// scopes holds the data around the item when bindVars bound the call, which is a var: see scopedVar.
	scopes []any
}

func (c *call) eval(data any) any {
	switch {
	case c.hasPath:
		if value, found := walkPath(c.path, data); found {
			return value
		}
		for _, scope := range c.scopes {
			if value, found := walkPath(c.path, scope); found && isKeyOf(scope, c.values) {
				return value
			}
		}
		return nil
	case c.scopes != nil:
		return scopedVar{values: c.values, scopes: c.scopes}.eval(data)
	case c.fn != nil:
		return c.fn(c.values, data)
	}
	return operation(c.operator, c.values, data)
}

// bind is bindVars for a call: only the parts of the call that have a var to bind are copied.
func (c *call) bind(data any) any {
	if !c.bindable {
		return c
	}

	bound := *c
	bound.values = bindVars(c.values, data)
	if c.operator == "var" {
		bound.scopes = append([]any{data}, c.scopes...)
	}
	return &bound
}

// pathPart is a part of a var path, between dots.
type pathPart struct {
	key string
	// index is the position the part selects in a list, or -1.
	index int
}

// parsePath splits a var path at its dots, skipping empty parts, like lookupPath.
func parsePath(path string) []pathPart {
	parts := []pathPart{}
	for more := true; more; {
		var part string
		part, path, more = strings.Cut(path, ".")
		if part == "" {
			continue
		}
		p := pathPart{key: part, index: -1}
		if i, ok := parseIndex(part, math.MaxInt); ok {
			p.index = i
		}
		parts = append(parts, p)
	}
	return parts
}

// walkPath is lookupPath for a parsed path.
func walkPath(path []pathPart, data any) (value any, found bool) {
	value = data
	for _, part := range path {
		switch v := value.(type) {
		case map[string]any:
			value, found = v[part.key]
		case []any:
			if found = part.index >= 0 && part.index < len(v); found {
				value = v[part.index]
			} else {
				value, found = property(v, part.key)
			}
		default:
			value, found = property(v, part.key)
		}

		if !found {
			return nil, false
		}
	}
	return value, data != nil
}

// varPath parses the path of a var when it is a string or a number of the rule.
func varPath(values any) ([]pathPart, bool) {
	switch path := values.(type) {
	case string:
		if path != "" {
			return parsePath(path), true
		}
	case float64:
		return parsePath(javascript.ToString(path)), true
	}
	return nil, false
}

// builtinCode holds the code of each built-in operator, which tells it from an operator that AddOperator registered
// under the same name: AddOperator always registers a new closure.
var builtinCode map[string]uintptr

func isBuiltin(name string, fn OperatorFn) bool {
	code, found := builtinCode[name]
	return found && reflect.ValueOf(fn).Pointer() == code
}

// pure lists the built-in operators whose result only depends on their arguments, so that a call with constant
// arguments can be computed once.
var pure = map[string]bool{
	"and": true, "or": true, "if": true, "?:": true, "!": true, "!!": true,
	"==": true, "!=": true, "===": true, "!==": true, "<": true, "<=": true, ">": true, ">=": true,
	"in": true, "+": true, "-": true, "*": true, "/": true, "%": true, "min": true, "max": true, "abs": true,
	"cat": true, "substr": true, "merge": true, "contains_all": true, "contains_any": true, "contains_none": true,
}

// linker links the calls of an optimized rule to a map of operators.
type linker struct {
	operators map[string]OperatorFn
}

func (l *linker) link(value any) any {
	switch v := value.(type) {
	case *node:
		return l.call(v.operator, v.values)
	case map[string]any:
		if len(v) == 1 {
			for operator, values := range v {
				return l.call(operator, values)
			}
		}
		// data
		return v
	case []any:
		if allPrimitive(v) {
			return v
		}
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = l.link(item)
		}
		return out
	}
	return value
}

func (l *linker) call(operator string, values any) any {
	c := &call{operator: operator}
	fn, found := l.operators[operator]
	builtin := found && isBuiltin(operator, fn)
	if found {
		c.fn = fn
	}
	if builtin {
		c.values = l.linkArgs(operator, values)
	} else {
		c.values = l.link(values)
	}

	if operator == "var" {
		// Like bindVars, look at the path in the rule: a path that a call computes may read the outer data, even when
		// linking replaced the call with its result.
		c.bindable = !readsItem(values)
		if builtin {
			c.path, c.hasPath = varPath(c.values)
		}
	} else {
		c.bindable = isBindable(c.values)
	}

	if builtin && pure[operator] && isConstant(c.values) {
		if value, ok := fold(fn, c.values); ok {
			return value
		}
	}
	return c
}

// linkArgs links the arguments of a built-in operator. The list that "filter", "map", "reduce", "all", "some" and
// "none" iterate over is kept as it is when it is a list of the rule: its objects with one key may be data, which
// evaluateList decides.
func (l *linker) linkArgs(operator string, values any) any {
	switch operator {
	case "filter", "map", "reduce", "all", "some", "none":
		list, isList := values.([]any)
		if !isList || len(list) == 0 {
			break
		}
		if _, isData := list[0].([]any); !isData {
			break
		}
		out := make([]any, len(list))
		out[0] = list[0]
		for i, item := range list[1:] {
			out[i+1] = l.link(item)
		}
		return out
	}
	return l.link(values)
}

// isBindable reports whether bindVars may change a linked value.
func isBindable(value any) bool {
	switch v := value.(type) {
	case *call:
		return v.bindable
	case map[string]any:
		if len(v) != 1 {
			return false
		}
		for key, values := range v {
			if key == "var" {
				return !readsItem(values)
			}
			return isBindable(values)
		}
	case []any:
		for _, item := range v {
			if isBindable(item) {
				return true
			}
		}
	}
	return false
}

// isConstant reports whether evaluating a linked value does not depend on data.
func isConstant(value any) bool {
	switch v := value.(type) {
	case *call:
		return false
	case map[string]any:
		// An object with one key is a call that was not linked. Any other object is data.
		return len(v) != 1
	case []any:
		for _, item := range v {
			if !isConstant(item) {
				return false
			}
		}
	}
	return true
}

// fold computes a call to a pure operator whose arguments are constant, unless it panics or its result is a list or
// an object, which must be new each time.
func fold(fn OperatorFn, values any) (value any, ok bool) {
	defer func() {
		if recover() != nil {
			value, ok = nil, false
		}
	}()
	value = fn(values, nil)
	if value != nil && !isPrimitive(value) {
		return nil, false
	}
	return value, true
}
