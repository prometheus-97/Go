package main

import "fmt"

// := notation can only be used within functions so for package level variable we need to use var
var middleName = "Cane"

type EmployeeCompany struct {
	FirstName string
	LastName  string
	Age       int
}

func main() {
	middleName := "Cane"
	fmt.Println("Hello" + "World")
	fmt.Println("9 X 10 =", 9*10)
	fmt.Println("180.18/2.0 = ", 180.18/2.0)

	fmt.Println(true && false)
	fmt.Println(true || false)
	fmt.Println(!true)

	// variable declaration
	var name string = "John"
	// type inferred by the go compiler
	name1 := "Jane"

	fmt.Println(name, name1)

	// ---- SCOPE

	// fmt.Printf(firstName) -> outside the scope
	fmt.Println(middleName)
	// Variables live within their scope so their lifetime is in their scope so when we enter the scope the variable is created and when we move out the variable is destroyed

	// Naming Conventions
	// Pascal Case -> Structs, interfaces, enums
	// snake_case -> variables, constants, filenames
	// uppercase -> constants
	// package name should be lowercase without any snake case

	const MAXRETRIES = 5
	employeeID := 100
	fmt.Println(employeeID)
}

func printname() {
	firstName := "Micheal"
	fmt.Println(firstName)
	fmt.Println(middleName)
}
