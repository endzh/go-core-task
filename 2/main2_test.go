package main

import (
	"reflect"
	"testing"
)

func TestSliceExample(t *testing.T) {
	input := []int{1, 2, 0, 4, 5, 6, 7, 8, 9}
	expected := []int{2, 0, 4, 6, 8}
	result := sliceExample(input)

	if reflect.DeepEqual(result, expected) == false {
		t.Errorf("Result was incorrect, got: %v, want: %v", result, expected)
	}
}

func TestAddElements(t *testing.T) {
	input := []int{1, 2, 3}
	expected := []int{1, 2, 3, 10}
	result := addElements(input, 10)

	if reflect.DeepEqual(result, expected) == false {
		t.Errorf("Result was incorrect, got: %v, want: %v", expected, expected)
	}
}

func TestCopySlice(t *testing.T) {
	input := []int{5, 6, 7}
	copy := copySlice(input)
	input[0] = 33

	if reflect.DeepEqual(input, copy) {
		t.Errorf("The copy is changed from the original")
	}
}

func TestRemoveElement(t *testing.T) {
	input := []int{1, 2, 3, 4, 5}
	expected := []int{1, 2, 4, 5}
	result := removeElement(input, 2)

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("Result was incorrect, got: %v, want: %v", result, expected)
	}
}
