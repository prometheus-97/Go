package main

import (
	"fmt"
	"slices"
	"strings"
)

// Your solution file must define:
//
//	func secondLargest(nums []int) (int, bool)
//	func topWords(sentence string) (order []string, counts map[string]int, top string)
func secondLargest(nums []int) (int, bool) {
	if len(nums) == 0 {
		return 0, false
	}
	largest, previousLargest := -100, -100

	for i, v := range nums {
		if v >= largest {
			if i != 0 && largest != v {
				previousLargest = largest
			}
			largest = v
		} else {
			previousLargest = max(previousLargest, v)
		}
	}
	if previousLargest == -100 {
		return 0, false
	}
	return previousLargest, true
}

func topWords(sentence string) ([]string, map[string]int, string) {
	mpp := make(map[string]int)
	str := strings.Fields(strings.ToLower(sentence))
	var order []string

	for _, word := range str {
		_, ok := mpp[word]
		if ok {
			mpp[word] += 1
		} else {
			order = append(order, word)
			mpp[word] = 1
		}
	}
	max := 0
	var strMax string
	for _, v := range mpp {
		if v > max {
			max = v
		}
	}

	for _, v := range str {
		if mpp[v] == max {
			strMax = v
			break
		}
	}

	return order, mpp, strMax
}

func sortString(s string) string {
	r := []rune(s)
	slices.Sort(r)
	return string(r)
}

func groupAnagrams(words []string) [][]string {
	mpp := make(map[string][]string)
	for _, v := range words {
		str := sortString(v)
		mpp[str] = append(mpp[str], v)
	}
	s1 := make([][]string, 0)
	for _, v := range mpp {
		s1 = append(s1, v)
	}
	return s1
}

func main() {
	str, mapp, strTop := topWords("go is fun and Go is fast")
	fmt.Println(str)    // [go is fun and fast]
	fmt.Println(mapp)   // map[and:1 fast:1 fun:1 go:2 is:2]
	fmt.Println(strTop) // go

	str, mapp, strTop = topWords("a b b")
	fmt.Println(str)    // [a b]
	fmt.Println(mapp)   // map[a:1 b:2]
	fmt.Println(strTop) // b

	str, mapp, strTop = topWords("x y y x")
	fmt.Println(str)    // [x y]
	fmt.Println(mapp)   // map[x:2 y:2]
	fmt.Println(strTop) // x

	str, mapp, strTop = topWords("  Hi   hi HI ")
	fmt.Println(str)    // [hi]
	fmt.Println(mapp)   // map[hi:3]
	fmt.Println(strTop) // hi

	str, mapp, strTop = topWords("")
	fmt.Println(str)    // []
	fmt.Println(mapp)   // map[]
	fmt.Println(strTop) // (empty line)

	fmt.Println(secondLargest([]int{10, 5, 20, 8})) // 10 true
	fmt.Println(secondLargest([]int{7, 7, 7}))      // 0 false
	fmt.Println(secondLargest([]int{-3, -1, -2}))   // -2 true
	fmt.Println(secondLargest([]int{}))             // 0 false
	fmt.Println(secondLargest(nil))                 // 0 false
	fmt.Println(secondLargest([]int{5}))            // 0 false
	fmt.Println(secondLargest([]int{9, 9, 4}))      // 4 true
	fmt.Println(secondLargest([]int{1, 2, 3, 4}))   // 3 true
	fmt.Println(secondLargest([]int{4, 3, 2, 1}))   // 3 true
	fmt.Println(secondLargest([]int{0, 5}))         // 0 true

	fmt.Println(groupAnagrams([]string{"eat", "tea", "tan", "ate", "nat", "bat"})) // [[eat tea ate] [tan nat] [bat]]
	fmt.Println(groupAnagrams([]string{"abc", "cab", "abcc"}))                     // [[abc cab] [abcc]]
	fmt.Println(groupAnagrams([]string{"a", "b", "a"}))                            // [[a a] [b]]
	fmt.Println(groupAnagrams([]string{}))                                         // []
}
