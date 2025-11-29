package main

import (
	"fmt"
	"sync"
)

func main() {
	ch1 := make(chan int)
	go func() {
		defer close(ch1)
		ch1 <- 1
		ch1 <- 2
	}()

	ch2 := make(chan int)
	go func() {
		defer close(ch2)
		ch2 <- 3
		ch2 <- 4
	}()

	mergeg := merge(ch1, ch2)
	fmt.Println(mergeg)
	for value := range mergeg {
		fmt.Println(value)
	}
}

func merge(chs ...<-chan int) <-chan int {
	wg := sync.WaitGroup{}
	result := make(chan int)

	output := func(ch <-chan int) {
		defer wg.Done()
		for n := range ch {
			result <- n
		}
	}

	wg.Add(len(chs))

	for _, ch := range chs {
		go output(ch)
	}

	go func() {
		wg.Wait()
		close(result)
	}()

	return result
}
