package context7testdemo

import (
	"testing"
)

func TestDiv(t *testing.T) {
	tests := []struct {
		name      string
		a, b      int
		expected  int
		expectErr bool
	}{
		{"positive numbers", 10, 2, 5, false},
		{"negative numbers", -10, -2, 5, false},
		{"mixed numbers", -10, 2, -5, false},
		{"division by zero", 10, 0, 0, true},
		{"zero divided by number", 0, 5, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Div(tt.a, tt.b)

			if tt.expectErr {
				if err == nil {
					t.Errorf("Div(%d, %d) expected error but got none", tt.a, tt.b)
				}
				if err != ErrDivisionByZero {
					t.Errorf("Div(%d, %d) expected ErrDivisionByZero but got %v", tt.a, tt.b, err)
				}
			} else {
				if err != nil {
					t.Errorf("Div(%d, %d) unexpected error: %v", tt.a, tt.b, err)
				}
				if result != tt.expected {
					t.Errorf("Div(%d, %d) = %d; expected %d", tt.a, tt.b, result, tt.expected)
				}
			}
		})
	}
}
