package main

import "fmt"

func main() {
	a := []int{1, 3, 58, 678, 64}
	b := []int{64, 2, 3, 43}
	fmt.Println(Intersection(a, b))
}

func Intersection(slice1 []int, slice2 []int) (bool, []int) {
	set := make(map[int]bool)
	result := make([]int, 0)

	for _, v := range slice1 {
		set[v] = true
	}
	for _, v := range slice2 {
		if set[v] {
			result = append(result, v)
		}
	}

	return len(result) > 0, result
}
