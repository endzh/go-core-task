package main

import (
	"testing"
)

func TestTransformation(t *testing.T) {
	ch1 := make(chan uint8)
	ch2 := make(chan float64)

	go Transformation(ch1, ch2)

	testCases := []struct {
		input    uint8
		expected float64
	}{
		{1, 1},
		{2, 8},
		{3, 27},
		{4, 64},
		{5, 125},
		{10, 1000},
		{0, 0},
	}

	go func() {
		defer close(ch1)
		for _, tc := range testCases {
			ch1 <- tc.input
		}
	}()

	for i := 0; i < len(testCases); i++ {
		result := <-ch2
		expected := testCases[i].expected

		if result != expected {
			t.Errorf("Result was incorrect, got: %.2f, want: %.2f", result, expected)
		}
	}

	_, ok := <-ch2
	if ok {
		t.Error("The ch2 channel must be closed")
	}
}

func TestTransformationEmptyChannel(t *testing.T) {
	ch1 := make(chan uint8)
	ch2 := make(chan float64)

	go Transformation(ch1, ch2)

	close(ch1)

	_, ok := <-ch2
	if ok {
		t.Error("The ch2 channel must be closed")
	}
}

func TestTransformationClose(t *testing.T) {
	ch1 := make(chan uint8)
	ch2 := make(chan float64)

	go Transformation(ch1, ch2)

	go func() {
		ch1 <- 5
		close(ch1)
	}()

	result := <-ch2
	expected := 125.0
	if result != expected {
		t.Errorf("Result was incorrect, got: %.2f, want: %.2f", result, expected)
	}

	_, ok := <-ch2
	if ok {
		t.Error("The ch2 channel must be closed")
	}
}
