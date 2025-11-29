package main

import (
	"testing"
	"time"
)

func TestNewSemaphore(t *testing.T) {
	tests := []struct {
		name  string
		slots int
	}{
		{"zero slots", 0},
		{"one slot", 1},
		{"five slots", 5},
		{"ten slots", 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sem := NewSemaphore(tt.slots)
			if sem == nil {
				t.Error("NewSemaphore returned nil")
			}
		})
	}
}

func TestAcquireRelease(t *testing.T) {
	sem := NewSemaphore(1)

	sem.Acquire()
	sem.Release()
}

func TestWait(t *testing.T) {
	sem := NewSemaphore(3)

	for i := 0; i < 3; i++ {
		sem.Acquire()
	}

	sem.Wait(2)

	acquired := make(chan bool, 2)
	for i := 0; i < 2; i++ {
		go func() {
			sem.Acquire()
			acquired <- true
		}()
	}

	for i := 0; i < 2; i++ {
		select {
		case <-acquired:
			// Успех
		case <-time.After(100 * time.Millisecond):
			t.Error("Wait should have released slots")
		}
	}
}

func BenchmarkSemaphoreAcquireRelease(b *testing.B) {
	sem := NewSemaphore(1)
	for i := 0; i < b.N; i++ {
		sem.Acquire()
		sem.Release()
	}
}

func BenchmarkSemaphoreWait(b *testing.B) {
	sem := NewSemaphore(100)
	for i := 0; i < b.N; i++ {
		sem.Wait(50)
	}
}
