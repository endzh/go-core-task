package main

import (
	"fmt"
	"math/rand"
)

func main() {
	for num := range RandomNumberGenerator(5) {
		fmt.Printf("Получено число: %d\n", num)
	}
}

func RandomNumberGenerator(count int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for i := 0; i < count; i++ {
			ch <- rand.Intn(100)
		}
	}()
	return ch
}
