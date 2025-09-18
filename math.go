package context7testdemo

// Add performs addition of two integers
func Add(a, b int) int {
	return a + b
}

// Sub performs subtraction of two integers
func Sub(a, b int) int {
	return a - b
}

// Mul performs multiplication of two integers
func Mul(a, b int) int {
	return a * b
}

// Div performs division of two integers, returns quotient and error if divisor is zero
func Div(a, b int) (int, error) {
	if b == 0 {
		return 0, ErrDivisionByZero
	}
	return a / b, nil
}