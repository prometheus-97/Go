package main

// packages are used to divide the program into different units
// main package tells the compiler that this is the starting point of the program

import (
	"fmt"
	h "net/http" // h is used instead of http
)

// Go's compiler always checks for running the main function as the entrypoint
func main() {
	fmt.Println("Hello World")
	// go run filename -> compiling and execution of the code, here the compiler creates a temporaru executable file in a temporary folder on the disk
	// go build filename -> coverting the code into a persistent executable file

	// runtime -> The Go runtime handles the execution of our program, memory allocation and garbage collection
	// compiler -> The Go compiler converts the code into a machine code for the targeted platforms like x86 or ARM based architecture

	// if compiler converts the code into executable binary why runtime is needed
	// 1> Garbage collection
	// 2> Concurrency
	// 3> runtime libraries, support and cross platform compatibility

	// languages like C,C++ do not have any runtime they directly convert the code into machine code and the developers themselves handle memory management, multi threading

	// standard libraries -> modules and packages that are already provided during go installaton like http, fmt, crypto etc
	// import -> integrates external libraries in our source code, if all packages and library is included in our program then the executable binary would be bloated with many things which are not needed for our program
	// so we import those functions which are needed for our code the go compiler and linker only include those import which are needed for our program this concept is known as tree shaking

	resp, err := h.Get("https://jsonplaceholder.typicode.com/posts/1")
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}
	defer resp.Body.Close()

	fmt.Println("HTTP Response Status", resp.Status)

	// Tree Shaking
	// During build time tree shaking uses static analysis to find those packages which are explictly used in our program and then eliminate the used parts in our final build hence reducing the executable binary

	// data types
	// integers -> signed(int8,int16,int32,int64) unsigned(uint8,uint16,uint32,uint64)
	// float -> (float32,float64)
	// complex numbers -> (complex64,complex128)
	// boolean -> (true,false)
	// Strings -> sequence of bytes

	// compound data types
	// arrays, structs, pointers, map, slices, functions, channels, json, text and html templates

	// zero values -> values assigned to a variable which are declared with no value
	// Integer types (int, int8, int16, int32, int64, uint, etc.)
	// Zero value: 0

	// Floating-point types (float32, float64)
	// Zero value: 0.0

	// Boolean type (bool)
	// Zero value: false

	// String type (string)
	// Zero value: "" (empty string)

	// Pointer types
	// Zero value: nil

	// Slice types
	// Zero value: nil

	// Map types
	// Zero value: nil

	// Channel types
	// Zero value: nil

	// Function types
	// Zero value: nil

	// Interface types
	// Zero value: nil

	// Array types
	// Zero value: An array whose elements have their respective zero values

	// Struct types
	// Zero value: A struct whose fields have their respective zero values

	// Complex types (complex64, complex128)
	// Zero value: 0 + 0i
}
