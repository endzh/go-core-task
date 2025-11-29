package main

type StringIntMap struct {
	intMap map[string]int
}

func main() {
	ki := StringIntMap{
		intMap: make(map[string]int),
	}

	ki.Add("пять", 5)
	ki.Add("шесть", 6)

}

func (sm *StringIntMap) Add(key string, value int) {
	sm.intMap[key] = value
}
func (sm *StringIntMap) Remove(key string) {
	delete(sm.intMap, key)
}
func (sm *StringIntMap) Copy() map[string]int {
	newMap := make(map[string]int)
	for k, v := range sm.intMap {
		newMap[k] = v
	}
	return newMap
}
func (sm *StringIntMap) Exists(key string) bool {
	_, ok := sm.intMap[key]
	return ok
}
func (sm *StringIntMap) Get(key string) (int, bool) {
	v, ok := sm.intMap[key]
	return v, ok
}
