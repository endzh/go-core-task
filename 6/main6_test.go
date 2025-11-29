package main

import "testing"

func TestRandomNumberGeneratorCount(t *testing.T) {
	count := 5
	ch := RandomNumberGenerator(count)

	received := 0
	for range ch {
		received++
	}

	if received != count {
		t.Errorf("%d numbers expected, %d received", count, received)
	}
}

func TestRandomNumberGeneratorRange(t *testing.T) {
	count := 10
	ch := RandomNumberGenerator(count)

	for num := range ch {
		if num < 0 || num >= 100 {
			t.Errorf("The number %d is not in the range", num)
		}
	}
}
