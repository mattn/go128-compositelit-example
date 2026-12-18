package main

import "fmt"

type Point struct{ X, Y int }

type Config struct {
	Name string
	Pos  Point
	Tags []string
	Opts map[string]int
}

// Return values: before Go 1.28 you had to write `return Point{0, 0}`.
func origin() Point {
	return {0, 0}
}

// If the context expects a pointer, `&` can be omitted too: same as &Point{x, y}.
func newPoint(x, y int) *Point {
	return {x, y}
}

func show(c Config) {
	fmt.Printf("%+v\n", c)
}

func main() {
	// Assignment
	var p Point
	p = {1, 2} // same as p = Point{1, 2}
	fmt.Println(p, origin(), *newPoint(3, 4))

	// Function arguments, including nested fields.
	// Before Go 1.28:
	//   show(Config{Name: "app", Pos: Point{5, 6}, Tags: []string{"a", "b"}, Opts: map[string]int{"debug": 1}})
	show({Name: "app", Pos: {5, 6}, Tags: {"a", "b"}, Opts: {"debug": 1}})

	// Struct fields assigned later.
	var c Config
	c.Pos = {7, 8}
	c.Tags = {"x"}
	fmt.Printf("%+v\n", c)

	// Channel sends are assignments too.
	ch := make(chan Point, 1)
	ch <- {9, 10}
	fmt.Println(<-ch)

	// Still illegal: there is no type to infer from.
	//   q := {1, 2}
}
