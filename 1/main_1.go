package main

import (
	"crypto/sha256"
	"fmt"
	"strconv"
)

func main() {
	var (
		number1    int       = 42
		number2    int       = 052
		number3    int       = 0x2A
		pi         float64   = 3.1415926
		s          string    = "hello world"
		isActive   bool      = true
		complexNum complex64 = 1 + 2i
	)

	PrintVariableTypes(number1)
	PrintVariableTypes(number2)
	PrintVariableTypes(number3)
	PrintVariableTypes(pi)
	PrintVariableTypes(s)
	PrintVariableTypes(isActive)
	PrintVariableTypes(complexNum)

	resultString := TransformString(number1, number2, number3, pi, s, isActive, complexNum)

	resultRune := TransformRune(resultString)

	HashWithSaltSHA256(resultRune)
}

func PrintVariableTypes(v any) {
	fmt.Printf("Тип переменной: %T\n", v)
}

func TransformString(vars ...interface{}) string {
	var result string
	for _, v := range vars {
		switch val := v.(type) {
		case int:
			result += strconv.Itoa(val)
		case float64:
			result += strconv.FormatFloat(val, 'f', -1, 64)
		case string:
			result += val
		case bool:
			result += strconv.FormatBool(val)
		case complex64:
			result += strconv.FormatComplex(complex128(val), 'f', -1, 64)
		default:
			result += fmt.Sprint(val)
		}
	}
	return result
}

func TransformRune(str string) []rune {
	return []rune(str)
}

func HashWithSaltSHA256(r []rune) [32]uint8 {
	mid := len(r) / 2
	salt := []rune("go-2024")
	runesSalt := append(r[:mid], append(salt, r[mid:]...)...)
	hash := sha256.Sum256([]byte(string(runesSalt)))
	fmt.Println("Конечный результат", hash)
	return hash
}
