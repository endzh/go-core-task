package main

import (
	"fmt"
	"math"
)

func main() {
	ch1 := make(chan uint8)
	ch2 := make(chan float64)

	go Transformation(ch1, ch2)

	go func() {
		defer close(ch1)
		numbers := []uint8{1, 2, 3, 4, 5, 10}
		for _, num := range numbers {
			ch1 <- num
			fmt.Printf("Отправлено в первый канал: %d\n", num)
		}
	}()

	for result := range ch2 {
		fmt.Printf("Конечный результат: %.2f\n", result)
	}

	fmt.Println("Работа завершена")
}

func Transformation(ch1 <-chan uint8, ch2 chan float64) {
	defer close(ch2)

	for num := range ch1 {
		result := math.Pow(float64(num), 3)
		fmt.Printf("Изменение: %d -> %.2f\n", num, result)
		ch2 <- result
	}
	fmt.Println("Функция завершена")
}
