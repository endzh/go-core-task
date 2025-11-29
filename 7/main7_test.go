package main

import (
	"reflect"
	"sort"
	"testing"
	"time"
)

func TestMergeBasic(t *testing.T) {
	ch1 := make(chan int)
	ch2 := make(chan int)

	go func() {
		defer close(ch1)
		ch1 <- 1
		ch1 <- 2
	}()

	go func() {
		defer close(ch2)
		ch2 <- 3
		ch2 <- 4
	}()

	merged := merge(ch1, ch2)

	var result []int
	for num := range merged {
		result = append(result, num)
	}

	sort.Ints(result)
	expected := []int{1, 2, 3, 4}

	if !reflect.DeepEqual(result, expected) {
		t.Errorf("merge = %v, want %v", result, expected)
	}
}

func TestMergeEmptyChannels(t *testing.T) {
	ch1 := make(chan int)
	ch2 := make(chan int)

	go func() {
		defer close(ch1)
	}()

	go func() {
		defer close(ch2)
	}()

	merged := merge(ch1, ch2)

	select {
	case _, ok := <-merged:
		if ok {
			t.Error("The channel must be closed")
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("The channel is not closed")
	}
}

func TestMergeChannelClose(t *testing.T) {
	ch1 := make(chan int)
	ch2 := make(chan int)

	go func() {
		defer close(ch1)
		ch1 <- 1
	}()

	go func() {
		defer close(ch2)
		ch2 <- 2
	}()

	merged := merge(ch1, ch2)

	for range merged {
	}

	_, ok := <-merged
	if ok {
		t.Error("The channel is not closed")
	}
}
