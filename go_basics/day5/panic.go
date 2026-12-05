package main

import "fmt"

func main() {
	// panic
	// Stops the execution of function, unwinds the stack and executes any defferred function

	process(10)
	process(-2)
}

func process(input int) {
	defer fmt.Println("Deferred 1")
	defer fmt.Println("Deferred 2")
	if input < 0 {
		defer fmt.Println("Before Panic")
		panic("input must be a non negative number")
		defer fmt.Println("After Panic")
	}
	defer fmt.Println("Deferred 5")
	fmt.Println("Processing input: ", input)
}

// Processing input:  10
// Deferred 5
// Deferred 2
// Deferred 1
// Before Panic
// Deferred 2
// Deferred 1
// panic: input must be a non negative number
