package tests

import (
	"testing"
	"testing-in-go/mathutil"
)

func TestSum(t *testing.T) {
	got := mathutil.Sum(3, 3)
	expected := 5

	if got != expected {
		t.Errorf("Add(2, 3) = %d;", got)
	}
}
