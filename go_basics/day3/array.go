package main

import "fmt"

func main() {
	var numbers [5]int
	fmt.Println(numbers) // [0 0 0 0 0]

	numbers[0] = 1
	fmt.Println(numbers) // [1 0 0 0 0]

	numbers[3] = 2
	fmt.Println(numbers) // [1 0 0 2 0]

	fruits := [4]string{"Apple", "Banana", "Orange", "Grapes"}
	fmt.Println(fruits)

	fmt.Println(fruits[2])

	// making a sparse array
	y := [12]int{1, 5: 4, 6, 10: 100, 15}
	fmt.Println(y) // [1 0 0 0 0 4 6 0 0 0 100 15]

	// using ... operator we dont need to declare the length
	z := [...]int{22, 33, 54, 245, 45}
	fmt.Println(z)

	originalArray := [3]int{1, 2, 3}
	copiedArray := originalArray
	copiedArray[1] = 4

	fmt.Println("Original array: ", originalArray) // [1 2 3]
	fmt.Println("Copied array: ", copiedArray)     // [1 4 3]

	for i, v := range numbers {
		fmt.Printf("Index: %d, Value: %d\n", i, v)
	}

	// underscore is blank identifier, used to store unused values
	for _, v := range numbers {
		fmt.Printf("Value: %d\n", v)
	}

	a, _ := someFunctions()
	fmt.Println(a)

	fmt.Println("The length of numbers array is", len(numbers))

	array1 := [3]int{1, 2, 3}
	array2 := [3]int{1, 2, 3}

	fmt.Println(array1 == array2) // true
	array2[1] = 4
	fmt.Println(array1 == array2) // false

	// multidimensional array
	matrix := [3][2]int{{11, 22}, {33, 44}, {55, 66}}
	fmt.Println(matrix) // [[11 22] [33 44] [55 66]]

	var copiedArray2 *[3]int = &originalArray
	copiedArray2[2] = 1
	fmt.Println(originalArray, *copiedArray2) // [1 2 1] [1 2 1]
}

func someFunctions() (int, int) {
	return 1, 2
}
