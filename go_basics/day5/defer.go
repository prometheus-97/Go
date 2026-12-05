package main

import "fmt"

func main() {
	process(10)
}

func process(i int) {
	// Deferred statements are executed in a LIFO order
	// In Deffered the parameters are processed during the time of they were encountered
	defer fmt.Println("Deferred i value: ", i)
	defer fmt.Println("First Deferred statement executed")
	defer fmt.Println("Second Deferred statement executed")
	defer fmt.Println("Third Deferred statement executed")
	i++
	fmt.Println("Normal execution statement")
	fmt.Println("i Value", i)

	// Uses
	// Resource Cleanup
	// Unlocking Mutexes
	// Logging and Tracing
}
