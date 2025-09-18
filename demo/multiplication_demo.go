package main

import (
	"fmt"

	"context7-test-demo"
)

func main() {
	fmt.Println("=== Multiplication Demo ===")

	// Basic multiplication
	a := 6
	b := 7
	result := context7testdemo.Mul(a, b)
	fmt.Printf("Basic: %d * %d = %d\n", a, b, result)

	// Multiplication with zero
	x := 15
	y := 0
	result2 := context7testdemo.Mul(x, y)
	fmt.Printf("With zero: %d * %d = %d\n", x, y, result2)

	// Negative number multiplication
	m := -5
	n := 4
	result3 := context7testdemo.Mul(m, n)
	fmt.Printf("Negative: %d * %d = %d\n", m, n, result3)

	// Large numbers
	p := 123
	q := 456
	result4 := context7testdemo.Mul(p, q)
	fmt.Printf("Large numbers: %d * %d = %d\n", p, q, result4)
}