package jsonlogic

import (
	"reflect"
	"strconv"
	"strings"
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

	// bindable is true when bindVars may replace a var of the call with a value from its data.
	bindable bool
}

func (c *call) eval(data any) any {
	switch {
	case c.hasPath:
		if data == nil {
			return nil
		}
		return walkPath(c.path, data)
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

	if c.operator == "var" {
		var found any
		if c.hasPath {
			if data != nil {
				found = walkPath(c.path, data)
			}
		} else {
			found = getVar(c.values, data)
		}
		if found == nil {
			return c
		}
		if !isPrimitive(found) {
			return literal{value: found}
		}
		return found
	}

	bound := *c
	bound.values = bindVars(c.values, data)
	return &bound
}

// pathPart is a part of a var path, between dots.
type pathPart struct {
	key string
	// index is the position the part selects in a list. isIndex is false when the part is not a number.
	index   int
	isIndex bool
}

// parsePath splits a var path at its dots, skipping empty parts, like lookupVar.
func parsePath(path string) []pathPart {
	parts := []pathPart{}
	for more := true; more; {
		var part string
		part, path, more = strings.Cut(path, ".")
		if part == "" {
			continue
		}
		p := pathPart{key: part}
		if f, err := strconv.ParseFloat(part, 64); err == nil {
			p.index, p.isIndex = int(f), true
		}
		parts = append(parts, p)
	}
	return parts
}

// walkPath looks a parsed path up in data, which is not nil, like lookupVar.
func walkPath(path []pathPart, data any) any {
	value := data
	for _, part := range path {
		switch v := value.(type) {
		case map[string]any:
			value = v[part.key]
		case []any:
			if !part.isIndex || part.index < 0 || part.index >= len(v) {
				return nil
			}
			value = v[part.index]
		default:
			return nil
		}

		if value == nil {
			return nil
		}
	}
	return value
}

// varPath parses the path of a var when it is a string or a number of the rule.
func varPath(values any) ([]pathPart, bool) {
	switch path := values.(type) {
	case string:
		if path != "" {
			return parsePath(path), true
		}
	case float64:
		return parsePath(toString(path)), true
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

// position is where a value is in a rule, which tells what link may do with it.
type position uint8

const (
	// evaluated is a value that is evaluated with parseValues: a constant call may be replaced with its result.
	evaluated position = iota
	// asIs is a value whose type an operator inspects: its calls are kept.
	asIs
)

// linker links the calls of an optimized rule to a map of operators.
type linker struct {
	operators map[string]OperatorFn
}

func (l *linker) link(value any, pos position) any {
	switch v := value.(type) {
	case *node:
		return l.call(v.operator, v.values, pos)
	case map[string]any:
		if len(v) == 1 {
			for operator, values := range v {
				return l.call(operator, values, pos)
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
			out[i] = l.link(item, evaluated)
		}
		return out
	}
	return value
}

func (l *linker) call(operator string, values any, pos position) any {
	c := &call{operator: operator}
	fn, found := l.operators[operator]
	builtin := found && isBuiltin(operator, fn)
	if found {
		c.fn = fn
	}
	if builtin {
		c.values = l.linkArgs(operator, values)
	} else {
		c.values = l.link(values, evaluated)
	}

	if operator == "var" {
		// Like bindVars, look at the path in the rule: a path that a call computes reads the outer data, even when
		// linking replaced the call with its result.
		s, isString := values.(string)
		c.bindable = !isString || (s != "" && !strings.HasPrefix(s, "."))
		if builtin {
			c.path, c.hasPath = varPath(c.values)
		}
	} else {
		c.bindable = isBindable(c.values)
	}

	if pos == evaluated && builtin && pure[operator] && isConstant(c.values) {
		if value, ok := fold(fn, c.values); ok {
			return value
		}
	}
	return c
}

// linkArgs links the arguments of a built-in operator. "and", "or", "if", "?:", "filter", "map", "reduce", "all",
// "some" and "none" fail on arguments that are not a list, reporting their type, so those are kept as they are. The
// list that "filter", "map", "reduce", "all", "some" and "none" iterate over is data when it is a list of the rule,
// and the value of a call that gives it, the initial value of "reduce" and the condition of "reduce", "all", "some"
// and "none" are inspected, so they are not replaced with their result.
func (l *linker) linkArgs(operator string, values any) any {
	list, isList := values.([]any)
	scoped := false
	switch operator {
	case "and", "or", "if", "?:":
		if !isList {
			return values
		}
	case "filter", "map", "reduce", "all", "some", "none":
		if !isList {
			return values
		}
		scoped = true
	}
	if !scoped || len(list) == 0 {
		return l.link(values, evaluated)
	}

	out := make([]any, len(list))
	for i, item := range list {
		switch {
		case i == 0:
			if _, isData := item.([]any); isData {
				out[i] = item
			} else {
				out[i] = l.link(item, asIs)
			}
		case i == 2 && operator == "reduce", i == 1 && operator != "filter" && operator != "map":
			out[i] = l.link(item, asIs)
		default:
			out[i] = l.link(item, evaluated)
		}
	}
	return out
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
				s, isString := values.(string)
				return !isString || (s != "" && !strings.HasPrefix(s, "."))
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
