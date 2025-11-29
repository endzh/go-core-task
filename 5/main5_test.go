package main

import (
	"slices"
	"sort"
	"testing"
)

func TestIntersection(t *testing.T) {
	slice1 := []int{65, 3, 58, 678, 64}
	slice2 := []int{64, 2, 3, 43}
	expected := []int{64, 3}
	sort.Ints(expected)
	ok, result := Intersection(slice1, slice2)
	sort.Ints(result)
	if !ok {
		t.Errorf("An error, since the intersection should be")
	}

	if slices.Equal(expected, result) == false {
		t.Errorf("Result was incorrect, got: %v, want: %v", result, expected)
	}
}
