package main

import (
	"fmt"
)

func main() {
	message := "Hello World"

	for i, v := range message {
		fmt.Println(i, v)         // index unicode value
		fmt.Println(i, string(v)) // index char
	}

	fmt.Println(message)         // Hello World
	fmt.Println(message[2])      // 108
	fmt.Println([]byte(message)) // [72 101 108 108 111 32 87 111 114 108 100]

	// arrays, slices, strings -> range iterates in specified order
	// maps -> range iterates in unspecified order
	// channels -> range iterates until the channel is closed
}
