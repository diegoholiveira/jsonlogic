# Go JsonLogic

![test workflow](https://github.com/diegoholiveira/jsonlogic/actions/workflows/test.yml/badge.svg)
![lint workflow](https://github.com/diegoholiveira/jsonlogic/actions/workflows/lint.yml/badge.svg)
[![codecov](https://codecov.io/gh/diegoholiveira/jsonlogic/branch/main/graph/badge.svg)](https://codecov.io/gh/diegoholiveira/jsonlogic)
[![Go Report Card](https://goreportcard.com/badge/github.com/diegoholiveira/jsonlogic)](https://goreportcard.com/report/github.com/diegoholiveira/jsonlogic)

Implementation of [JsonLogic](http://jsonlogic.com) in Go Lang.

## What's JsonLogic?

JsonLogic is a DSL to write logic decisions in JSON. It's has a great specification and is very simple to learn.
The [official website](http://jsonlogic.com) has great documentation with examples.

## How to use it

The use of this library is very straightforward. Here's a simple example:

```go
package main

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/diegoholiveira/jsonlogic/v3"
)

func main() {
	logic := strings.NewReader(`{"==": [1, 1]}`)
	data := strings.NewReader(`{}`)

	var result bytes.Buffer

	jsonlogic.Apply(logic, data, &result)

	fmt.Println(result.String())
}
```

This will output `true` in your console.

Here's another example, but this time using variables passed in the `data` parameter:

```go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/diegoholiveira/jsonlogic/v3"
)

type (
	User struct {
		Name     string `json:"name"`
		Age      int    `json:"age"`
		Location string `json:"location"`
	}

	Users []User
)

func main() {
	logic := strings.NewReader(`{
        "filter": [
            {"var": "users"},
            {">=": [
                {"var": ".age"},
                18
            ]}
        ]
    }`)

	data := strings.NewReader(`{
        "users": [
            {"name": "Diego", "age": 33, "location": "Florianópolis"},
            {"name": "Jack", "age": 12, "location": "London"},
            {"name": "Pedro", "age": 19, "location": "Lisbon"},
            {"name": "Leopoldina", "age": 30, "location": "Rio de Janeiro"}
        ]
    }`)

	var result bytes.Buffer

	err := jsonlogic.Apply(logic, data, &result)
	if err != nil {
		fmt.Println(err.Error())

		return
	}

	var users Users

	decoder := json.NewDecoder(&result)
	decoder.Decode(&users)

	for _, user := range users {
		fmt.Printf("    - %s\n", user.Name)
	}
}
```

If you have a function you want to expose as a JsonLogic operation, you can use:

```go
package main

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/diegoholiveira/jsonlogic/v3"
)

func main() {
	// add a new operator "strlen" for get string length
	jsonlogic.AddOperator("strlen", func(values, data any) any {
		v, ok := values.(string)
		if ok {
			return float64(len(v)) // JSON numbers are float64
		}
		return float64(0)
	})

	logic := strings.NewReader(`{ "strlen": { "var": "foo" } }`)
	data := strings.NewReader(`{"foo": "bar"}`)

	var result bytes.Buffer

	jsonlogic.Apply(logic, data, &result)

	fmt.Println(result.String()) // the string length of "bar" is 3
}
```

A custom operator should return one of the [supported types](#supported-types) and must treat `values` and `data` as read-only. To change an object inside a rule, use the `set` operator, which works on a copy.

If you want to get the JsonLogic used, with the variables replaced by their values:

```go
package main

import (
	"fmt"
	"encoding/json"

	"github.com/diegoholiveira/jsonlogic/v3"
)

func main() {
	logic := json.RawMessage(`{ "==":[{ "var":"foo" }, true] }`)
	data := json.RawMessage(`{"foo": "false"}`)

	result, err := jsonlogic.GetJsonLogicWithSolvedVars(logic, data)

	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(string(result)) // will output {"==":["false",true]}
}
```

If you apply the same rule many times, prepare it once. `Prepare` checks the rule's types and optimizes it up front, so each `Apply` only checks the data and, for most operators, evaluates faster. A prepared rule is safe to share across goroutines:

```go
rule, err := jsonlogic.Prepare(map[string]any{"==": []any{map[string]any{"var": "foo"}, "bar"}})
if err != nil {
	fmt.Println(err)
}

result, err := rule.Apply(map[string]any{"foo": "bar"})
fmt.Println(result) // true
```

Preparing costs more than applying the rule once, so it pays off when a rule is applied more than a few times. Large lists of strings in `in` gain the most, but use extra memory. The arguments of `filter`, `map`, `reduce`, `all`, `some`, `none` and custom operators are not optimized.

## Supported types

JsonLogic works on JSON values, so this library uses the same Go types that [`encoding/json`](https://pkg.go.dev/encoding/json#Unmarshal) uses to unmarshal JSON into an interface value:

| JSON | Go |
|------|----|
| boolean | `bool` |
| number | `float64` |
| string | `string` |
| array | `[]any` |
| object | `map[string]any` |
| null | `nil` |

How this applies depends on where the value comes from:

- **`Apply` and `ApplyRaw`** decode JSON, so rules and data always have these types.
- **`ApplyInterface`, `Prepare` and a prepared rule's `Apply`** receive Go values and return an error if they find any other type, including `int`, structs and typed slices or maps such as `[]string`. Convert your values first, for example `float64(age)` instead of `age`.
- **Custom operators** should return these types. As a convenience, the other Go integer and float types (`int`, `int64`, `uint8`, `float32`...) are converted to `float64`, including inside `[]any` and `map[string]any`. Integers beyond 2^53 may lose precision. Any other type is left unchanged, and the built-in operators may not handle it.

## Compatibility with json-logic-js

This library follows [json-logic-js](https://github.com/jwadhams/json-logic-js), including how it converts values. These differences are kept on purpose:

| Rule | Here | json-logic-js |
|------|------|---------------|
| `var` inside `filter`, `all`, `some` and `none` | Reads the item first, then the outer data | Only reads the item |
| A path written with a dot at the start, like `{"var": ".age"}` | Only reads the item | Looks for an empty key |
| `{}` as a condition | False | True |
| `-` and `/` | Take any number of operands | Use the first two |
| `+` and `*` | Convert like `-` and `/`: `null` is 0, `true` is 1, `"5a"` is not a number | Use `parseFloat`: `null` and `true` are not numbers, `"5a"` is 5 |
| A single rule that gives a list, like `{"min": {"var": "numbers"}}` | The list is all the operands | The list is the first operand |
| A list of two items inside the list of `in`, like `{"in": [2, [[1, 3]]]}` | A range | An item |
| `>` and `>=` with three operands | Between, like `<` and `<=` | Ignore the third |
| Results that are not a number | An error when the result is JSON | `null` |
| An empty list compared with itself, like `{"==": [{"var": "l"}, {"var": "l"}]}` with `{"l": []}` | Different, since Go cannot tell empty lists apart | Equal |
| `missing_some` with a single key instead of a list, like `{"missing_some": [1, "name"]}` | The same as a list with that key | Counts the characters of the key as if they were keys |
| A `var` whose path is computed and gives an empty list | The whole data | `null` |
| `substr` and the length of a string | Count Unicode characters | Count UTF-16 units |

> ⚠️ **Warning**: When an item does not have the key, or the whole path, `{"var": "active"}` inside `filter`, `all`, `some` or `none` reads `active` from the outer data. Write `{"var": ".active"}` to read only the item. When both have the key, the outer value cannot be read there, so give it another name.

## Custom Operators (Non-standard)

> ⚠️ **Warning**: These operators are not part of the official JsonLogic specification and may be deprecated in future versions.

| Operator | Description | Example |
|----------|-------------|---------|
| `contains_all` | Returns `true` if **all** elements in the second array exist in the first array | `{"contains_all": [["a","b","c"], ["a","b"]]}` → `true` |
| `contains_any` | Returns `true` if **any** element in the second array exists in the first array | `{"contains_any": [["a","b"], ["x","a"]]}` → `true` |
| `contains_none` | Returns `true` if **no** elements in the second array exist in the first array | `{"contains_none": [["a","b"], ["x","y"]]}` → `true` |

Values are compared without conversion, so `1` and `"1"` are different. Objects and lists are equal when they have the same content.

# License

This project is licensed under the MIT License - see [LICENSE](./LICENSE) for details.
