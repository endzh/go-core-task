package main

import (
	"fmt"
)

type Semaphore chan struct{}

func NewSemaphore(slots int) Semaphore {
	return make(Semaphore, slots)
}

func (s Semaphore) Acquire() {
	s <- struct{}{}
}

func (s Semaphore) Release() {
	<-s
}

func (s Semaphore) Wait(count int) {
	for i := 0; i < count; i++ {
		s.Release()
	}
}

func main() {
	numbers := []int{1, 2, 3, 4, 5}
	n := len(numbers)

	sem := NewSemaphore(n)

	for _, num := range numbers {
		go func(n int) {
			defer sem.Acquire()
			fmt.Println(n)
		}(num)
	}

	sem.Wait(n)
	fmt.Println("Все горутины завершили работу")
}
