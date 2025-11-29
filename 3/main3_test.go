package main

import "testing"

func TestAddAndGet(t *testing.T) {
	m := StringIntMap{intMap: make(map[string]int)}
	m.Add("a", 1)
	m.Add("b", 2)

	if val, ok := m.Get("a"); !ok || val != 1 {
		t.Errorf("The key and value must exist")
	}
}

func TestRemove(t *testing.T) {
	m := StringIntMap{intMap: make(map[string]int)}
	m.Add("x", 100)
	m.Remove("x")

	if _, ok := m.Get("x"); ok {
		t.Error("The key has not been deleted")
	}
}

func TestExists(t *testing.T) {
	m := StringIntMap{intMap: make(map[string]int)}
	m.Add("key1", 42)

	if !m.Exists("key1") {
		t.Error("Key should exist")
	}
	if m.Exists("missing") {
		t.Error("Key should not exist")
	}
}

func TestCopy(t *testing.T) {
	m := StringIntMap{intMap: make(map[string]int)}
	m.Add("a", 10)
	m.Add("b", 20)

	copyMap := m.Copy()
	copyMap["a"] = 455

	if val, _ := m.Get("a"); val == 455 {
		t.Error("The copy must not be changed from the original")
	}
}

func TestOverwrite(t *testing.T) {
	m := StringIntMap{intMap: make(map[string]int)}
	m.Add("key", 1)
	m.Add("key", 2)

	if val, _ := m.Get("key"); val != 2 {
		t.Errorf("Value should be 2, got %d", val)
	}
}

func TestGetMissing(t *testing.T) {
	m := StringIntMap{intMap: make(map[string]int)}

	if val, ok := m.Get("missing"); ok || val != 0 {
		t.Errorf("Value should be 0, got %d\", val", val)
	}
}
