package tests

import (
	"testing"
	"testing-in-go/mathutil"
)

/* func TestSum(t *testing.T) {
	got := mathutil.Sum(3, 3)
	expected := 5

	if got != expected {
		t.Errorf("Add(2, 3) = %d;", got)
	}
} */

func TestSum(t *testing.T) {
	tests := []struct {
		name string
		a, b int
		want int
	}{
		{name: "Two positive numbers", a: 2, b: 3, want: 5},
		{name: "Sum with zero", a: 0, b: 7, want: 7},
		{name: "Negative numbers", a: -1, b: -5, want: -6},
	}

	for _, currentTest := range tests {
		t.Run(currentTest.name, func(t *testing.T) {
			t.Parallel()
			got := mathutil.Sum(currentTest.a, currentTest.b)
			if got != currentTest.want {
				t.Errorf("Sum(%d, %d) != %d was expected %d", currentTest.a, currentTest.b, got, currentTest.want)
			}
		})
	}
}
