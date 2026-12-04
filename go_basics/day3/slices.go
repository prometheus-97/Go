package main

import (
	"fmt"
	"slices"
)

// slices -> unlike arrays slices dont have a fixed length
func main() {
	// declaring slices
	slice1 := []int{10, 20, 30}
	slice2 := []int{10, 20, 4: 40, 7: 60, 80}
	slice3 := [][]int{{2, 3, 4}, {5, 6}}
	fmt.Println(slice1, slice2, slice3)

	// acessing index of a slice
	i1 := slice1[2]
	i2 := slice3[0][2]

	fmt.Println(i1, i2) // 30 4

	var x []int  // declares a slice with value nil
	y := []int{} // both represent [] but are fundamentally different

	// Slices are not comparable hence they give compile time error when compared
	// they can only be compared with nil

	fmt.Println(x == nil) // true
	fmt.Println(y == nil) // false
	// fmt.Println(x == y) // Compile timer error
	// The standard slices package provides two functions to compare slices
	// slices.Equal and slices.EqualFunc
	// slices.Equal returns true if the slices are of same length and all elements are ewyal and comparable
	// slices.EqualFunc lets us a pass a custom function to determine equality and does not require the slices elements to be comparable

	x1 := []int{1, 2, 3, 4, 5}
	x2 := []int{1, 2, 3, 4, 5}
	x3 := []int{1, 2, 3, 4, 5, 6}
	// x4 := []string{"a", "b", "c"}

	fmt.Println(slices.Equal(x1, x2))
	fmt.Println(slices.Equal(x2, x3))
	// fmt.Println(slices.Equal(x1, x4)) // compile time error
	// len
	fmt.Println(len(x2)) // 5
	fmt.Println(len(x))  // 0

	// append -> appends new data to the slices, it returns the new slice
	x = append(x, 20) // [20]
	fmt.Println(x)
	x1 = append(x1, 90)
	fmt.Println(x1) // [1 2 3 4 5 90]
	// appending more than one value
	x1 = append(x1, 8, 9, 58)
	fmt.Println(x1) // [1 2 3 4 5 90 8 9 58]

	// appending one slice on another slice
	// x2 := []int{1, 2, 3, 4, 5}
	// x3 := []int{1, 2, 3, 4, 5, 6}
	x3 = append(x3, x2...)
	fmt.Println(x3) // [1 2 3 4 5 6 1 2 3 4 5]

	// capacity
	// len vs capacity
	// len -> it is the number of consecutive memory locations which are assigned to the values of the slices
	// capacity -> it is the number of consecutive  memeory locations which are reserved to the values of the slices
	// capacity can be larger than the length
	// As we append new values to the slices its length starts increasing and once it reaches the capacity and if we then add new values
	// the go runtime would allocate a new backing array to the slices with larger capacity, the values in the old backing arrays are copied to the
	// new backing array

	// How capacity increases once len == capacity
	// when len == capacity go increases the capacity by a certain factor generally double for small cap
	x4 := []int{1, 2, 3}
	fmt.Println(len(x4), cap(x4)) // 3 3
	x4 = append(x4, 9)
	fmt.Println(len(x4), cap(x4)) // 4 6
	x4 = append(x4, 6, 7, 8, 9, 20)
	fmt.Println(len(x4), cap(x4)) // 9 12

	// if we know the maximum length of a slice to define then it is recommended to define the length
	// we use the make function to define the capacity of the backing array

	// make
	x5 := make([]int, 5) // declares a slice with len and capacity 5
	fmt.Println(x5)      // [0, 0, 0, 0, 0]
	// we can seperately initialize len and capacity
	x6 := make([]int, 5, 10)      // 5
	fmt.Println(len(x6), cap(x6)) // 10
	// specifying len > cap will give a runtime error

	// clear -> empties the array but does not change the length
	clear(x6)
	fmt.Println(x6, len(x6), cap(x6)) // [0 0 0 0 0] 5 10
	s1 := []string{"hello", "go", "language"}
	fmt.Println(s1) // [hello go language]
	clear(s1)
	fmt.Println(s1) // 	[  ]

	// slicing slices
	letter := []string{"a", "b", "c", "d"}
	fmt.Println(letter)    // [a, b, c, d]
	letter1 := letter[:2]  // [a, b]
	letter2 := letter[1:]  // [b, c, d]
	letter3 := letter[1:3] // [b, c]
	letter4 := letter[:]   // [a, b, c, d]
	fmt.Println(letter1)
	fmt.Println(letter2)
	fmt.Println(letter3)
	fmt.Println(letter4)

	for i, v := range letter {
		fmt.Println(i, v)
	}

	fmt.Println(letter[3])

	twoD := make([][]int, 3)

	for i := range 3 {
		twoD[i] = make([]int, i+1)
		for j := range i + 1 {
			twoD[i][j] = i + j
		}
	}

	fmt.Println(twoD) // [[0] [1 2] [2 3 4]]
}
