package main

import "fmt"

func main() {
	sum := add(1, 2)
	fmt.Println(sum)
	fmt.Println(add(1, 2))

	a := 1
	b := changeA(a)
	fmt.Println(a, b)
}

func add(a int, b int) int {
	return a + b
}

func changeA(a int) int {
	a = 3
	return a
}
