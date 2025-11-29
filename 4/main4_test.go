package main

import (
	"slices"
	"sort"
	"testing"
)

func TestDifference(t *testing.T) {
	slice1 := []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"}
	slice2 := []string{"banana", "date", "fig"}
	expected := []string{"lead", "gno1", "apple", "cherry", "43"}
	sort.Strings(expected)
	result := Difference(slice1, slice2)
	sort.Strings(result)

	if slices.Equal(expected, result) == false {
		t.Errorf("Result was incorrect, got: %v, want: %v", expected, result)
	}
}
