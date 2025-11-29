package main

import (
	"crypto/sha256"
	"reflect"
	"testing"
)

func TestPrintVariableTypes(t *testing.T) {
	tests := []struct {
		name     string
		input    interface{}
		expected string
	}{
		{
			name:     "int type",
			input:    42,
			expected: "int",
		},
		{
			name:     "float64 type",
			input:    3.1415926,
			expected: "float64",
		},
		{
			name:     "string type",
			input:    "hello world",
			expected: "string",
		},
		{
			name:     "bool type",
			input:    true,
			expected: "bool",
		},
		{
			name:     "complex64 type",
			input:    complex64(1 + 2i),
			expected: "complex64",
		},
		{
			name:     "int slice type",
			input:    []int{1, 2, 3},
			expected: "[]int",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("PrintVariableTypes panicked with %v", r)
				}
			}()

			actualType := reflect.TypeOf(tt.input).String()
			if actualType != tt.expected {
				t.Errorf("Expected type %s, got %s", tt.expected, actualType)
			}

			PrintVariableTypes(tt.input)
		})
	}
}

func TestTransformString(t *testing.T) {
	tests := []struct {
		name     string
		input    []interface{}
		expected string
	}{
		{
			name:     "single int",
			input:    []interface{}{42},
			expected: "42",
		},
		{
			name:     "single float64",
			input:    []interface{}{3.1415926},
			expected: "3.1415926",
		},
		{
			name:     "single string",
			input:    []interface{}{"hello"},
			expected: "hello",
		},
		{
			name:     "single bool true",
			input:    []interface{}{true},
			expected: "true",
		},
		{
			name:     "single bool false",
			input:    []interface{}{false},
			expected: "false",
		},
		{
			name:     "single complex64",
			input:    []interface{}{complex64(1 + 2i)},
			expected: "(1+2i)",
		},
		{
			name:     "multiple types",
			input:    []interface{}{42, 3.14, "hello", true, complex64(1 + 2i)},
			expected: "423.14hellotrue(1+2i)",
		},
		{
			name:     "empty input",
			input:    []interface{}{},
			expected: "",
		},
		{
			name:     "octal and hex numbers",
			input:    []interface{}{052, 0x2A},
			expected: "4242",
		},
		{
			name:     "mixed with default case",
			input:    []interface{}{42, []int{1, 2, 3}},
			expected: "42[1 2 3]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := TransformString(tt.input...)
			if result != tt.expected {
				t.Errorf("Expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestTransformRune(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []rune
	}{
		{
			name:     "simple string",
			input:    "hello",
			expected: []rune{'h', 'e', 'l', 'l', 'o'},
		},
		{
			name:     "empty string",
			input:    "",
			expected: []rune{},
		},
		{
			name:     "string with unicode",
			input:    "привет",
			expected: []rune{'п', 'р', 'и', 'в', 'е', 'т'},
		},
		{
			name:     "string with numbers",
			input:    "123",
			expected: []rune{'1', '2', '3'},
		},
		{
			name:     "string with special characters",
			input:    "hello world!",
			expected: []rune{'h', 'e', 'l', 'l', 'o', ' ', 'w', 'o', 'r', 'l', 'd', '!'},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := TransformRune(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestHashWithSaltSHA256(t *testing.T) {
	tests := []struct {
		name     string
		input    []rune
		expected [32]byte
	}{
		{
			name:     "simple string",
			input:    []rune("hello"),
			expected: calculateExpectedHash([]rune("hello")),
		},
		{
			name:     "empty rune slice",
			input:    []rune{},
			expected: calculateExpectedHash([]rune{}),
		},
		{
			name:     "single character",
			input:    []rune("a"),
			expected: calculateExpectedHash([]rune("a")),
		},
		{
			name:     "unicode characters",
			input:    []rune("привет"),
			expected: calculateExpectedHash([]rune("привет")),
		},
		{
			name:     "numbers as runes",
			input:    []rune("12345"),
			expected: calculateExpectedHash([]rune("12345")),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := HashWithSaltSHA256(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("Expected hash %x, got %x", tt.expected, result)
			}
		})
	}

	t.Run("salt is added in the middle", func(t *testing.T) {
		input := []rune("12345678")
		result := HashWithSaltSHA256(input)

		emptyHash := [32]byte{}
		if result == emptyHash {
			t.Error("Hash result should not be empty")
		}

		expected := calculateExpectedHash(input)
		if result != expected {
			t.Errorf("Hash mismatch. Expected %x, got %x", expected, result)
		}
	})
}

func calculateExpectedHash(r []rune) [32]byte {
	mid := len(r) / 2
	salt := []rune("go-2024")
	runesSalt := append(r[:mid], append(salt, r[mid:]...)...)
	return sha256.Sum256([]byte(string(runesSalt)))
}
