package main

import (
	"fmt"

	"context7-test-demo"
)

func main() {
	a := 10
	b := 3

	result := context7testdemo.Sub(a, b)
	fmt.Printf("Subtraction demo: %d - %d = %d\n", a, b, result)

	// Another example
	x := 100
	y := 25
	result2 := context7testdemo.Sub(x, y)
	fmt.Printf("Another example: %d - %d = %d\n", x, y, result2)
}