package mathutil

import "testing"

func TestSum(t *testing.T) {
	got := Sum(3, 3)
	expected := 5

	if got != expected {
		t.Errorf("Add(2, 3) = %d;", got)
	}
}
