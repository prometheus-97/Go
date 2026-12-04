package main

import (
	"fmt"
	"maps"
)

func main() {
	// declaring a map
	map1 := map[string]int{}
	fmt.Println(map1 == nil) // false
	var map2 map[string]int
	fmt.Println(map2 == nil) // true

	// using make function
	myMap := make(map[string]int)
	fmt.Println(myMap == nil) // false

	m1 := map[string]int{}
	m1["age"] = 2
	fmt.Println(m1)

	teams := map[string][]string{
		"Orcas":   {"Fred", "Ralph", "Bijou"},
		"Lions":   {"Sarah", "Peter", " Billie"},
		"Kittens": {"Waldo", "Raul", "Ze"},
	}
	fmt.Println(teams["Orcas"]) // [Fred Ralph Bijou]
	fmt.Println(teams["tiger"]) // []
	teams["Tiger"] = []string{"Mundus"}

	fmt.Println(teams)

	// Deleting from maps
	delete(teams, "Lions")
	fmt.Println(teams["Lions"])

	// Empyting a map
	fmt.Println(len(teams))
	clear(teams)
	fmt.Println(teams)
	fmt.Println(len(teams))

	value, unknown := m1["age"]
	fmt.Println(value, unknown) // 2 true
	value2, unknown2 := m1["name"]
	fmt.Println(value2, unknown2) // 0 false

	// Comma ok idiom
	// identify whether the key has value zero or key does not exist

	mapp := map[string]int{
		"hello": 5,
		"world": 0,
	}

	v, ok := mapp["hello"]
	fmt.Println(v, ok) // 5 true

	v, ok = mapp["world"]
	fmt.Println(v, ok) // 0 true

	v, ok = mapp["name"]
	fmt.Println(v, ok) // 0 false

	// comparing maps -> we use the maps package to compare them
	mapp1 := map[string]int{}
	mapp2 := map[string]int{}
	mapp3 := map[string]int{}
	mapp1["count"] = 5
	mapp2["count"] = 5
	mapp3["count"] = 10

	fmt.Println(maps.Equal(mapp1, mapp2)) // true
	fmt.Println(maps.Equal(mapp2, mapp3)) // false

	var mpp2 map[string]string // nil
	// mpp2["key"] = "10" // cannot assign value for nil map like this

	mpp2 = make(map[string]string)
	mpp2["key"] = "10"
	fmt.Println(mpp2)

	// multidimensional map
	mpp3 := make(map[string]map[string]string)
	mpp3["key1"] = mpp2
	fmt.Println(mpp3["key1"])

	// using maps as sets
	intSet := map[int]bool{}
	vals := []int{5, 1, 2, 5, 8, 7, 3, 9, 1, 2, 10}

	for _, v := range vals {
		intSet[v] = true
	}
	fmt.Println(len(vals), len(intSet)) // 11 8
	fmt.Println(intSet[5])              // true
	fmt.Println(intSet[500])            // false
	if intSet[100] {
		fmt.Println("100 is in the set") // is not printed
	}

	// we can use struct in place of bool because empty struct occupies 0byte whereas bool occupies 1byte
	intSet2 := map[int]struct{}{}
	for _, v := range vals {
		intSet2[v] = struct{}{}
	}
	if _, ok := intSet2[5]; ok {
		fmt.Println("5 is in the set")
	}
}
