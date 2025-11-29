package main

import (
	"fmt"
	"math/rand"
)

func main() {
	originalSlice := make([]int, 10)
	for i := 0; i < len(originalSlice); i++ {
		originalSlice[i] = rand.Intn(27)
	}

	fmt.Println("Слайс с 10 случайными элементами:", originalSlice)
	fmt.Println("Слайс с четными значениями:", sliceExample(originalSlice))
	fmt.Println("Слайс с дополнительным числом:", addElements(originalSlice, 555))
	fmt.Println("Копия слайса:", copySlice(originalSlice))
	fmt.Println("Слайс с удаленным элементом:", removeElement(originalSlice, 9))
}

func sliceExample(slice []int) []int {
	var result []int
	for i := 0; i < len(slice); i++ {
		if slice[i]%2 == 0 {
			result = append(result, slice[i])
		}
	}
	return result
}

func addElements(slice []int, num int) []int {
	return append(slice, num)
}

func copySlice(slice []int) []int {
	newSlice := make([]int, len(slice))
	copy(newSlice, slice)
	return newSlice
}

func removeElement(slice []int, index int) []int {
	if index < 0 || index > len(slice)-1 {
		fmt.Println("Данный индекс отсутствует, поэтому слайс возвращается со всеми элементами")
		return slice
	}
	return append(slice[:index], slice[index+1:]...)
}
