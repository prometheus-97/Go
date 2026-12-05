package main

import (
	"errors"
	"fmt"
)

func main() {
	sum := add(1, 2)
	fmt.Println(sum)
	fmt.Println(add(1, 2))

	a := 1
	b := changeA(a)
	fmt.Println(a, b) // 1 3

	func() {
		fmt.Println("Hello Anonymous Function")
	}()

	greet := func() {
		fmt.Println("Hello Anonymous greet function")
	}

	greet()

	operation := add
	result := operation(3, 5)
	fmt.Println(result)

	// Passing function as an argument to a function
	result = applyOperation(5, 3, add)
	fmt.Println(result)

	// Returning a function from a function first parameter is of createMultiplier while the second parameter is of returned function
	result = createMultiplier(3)(4)
	fmt.Println(result)

	q, r := divide(28, 7)
	fmt.Println(q, r)

	comp, err := compare(2, 3)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(comp)
	}
}

func divide(a, b int) (int, int) {
	quotient := a / b
	remainder := a % b
	return quotient, remainder
}

func add(a int, b int) int {
	return a + b
}

func changeA(a int) int {
	a = 3
	return a
}

// Function that takes a function as an argument
func applyOperation(x int, y int, operation func(int, int) int) int {
	return operation(x, y)
}

// Function that returns a function
func createMultiplier(factor int) func(int) int {
	return func(x int) int {
		return x * factor
	}
}

func compare(a, b int) (string, error) {
	if a > b {
		return "a is greater than b", nil
	} else if b > a {
		return "b is greater than a", nil
	} else {
		return "", errors.New("Unable to compare which is greater")
	}
}
