package main

import "fmt"

func main() {
	slice1 := []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"}
	slice2 := []string{"banana", "date", "fig"}
	fmt.Println(Difference(slice1, slice2))
}

func Difference(slice1, slice2 []string) []string {
	set := make(map[string]bool)
	result := []string{}
	for _, v := range slice1 {
		set[v] = true
	}
	for _, v := range slice2 {
		set[v] = false
	}
	for k, _ := range set {
		if set[k] {
			result = append(result, k)
		}
	}
	return result
}
