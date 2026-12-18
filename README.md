# go128-compositelit-example

An example of **composite literals with omitted types**, introduced in Go 1.28
(golang/go#12854).

Until Go 1.27, the type of a composite literal could be omitted only for
elements (and map keys) inside an enclosing array, slice, or map literal.
In Go 1.28, the type may be omitted whenever it can be inferred from the
assignment context: assignments, return values, function arguments, struct
fields, channel sends, and so on.

```go
func origin() Point     { return {0, 0} }  // Point{0, 0}
func newPoint() *Point  { return {3, 4} }  // &Point{3, 4}

show({Name: "app", Pos: {5, 6}, Tags: {"a", "b"}})
```

If the context expects a pointer type, both `&` and the type can be omitted.
`q := {1, 2}` is still illegal because there is no type to infer from.

Requires `go 1.28` in go.mod.

```sh
go run .
# => {1 2} {0 0} {3 4}
# => {Name:app Pos:{X:5 Y:6} Tags:[a b] Opts:map[debug:1]}
# => {Name: Pos:{X:7 Y:8} Tags:[x] Opts:map[]}
# => {9 10}
```
