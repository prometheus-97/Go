package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	// for loop

	// iterating over a range
	for i := 1; i < 5; i++ {
		fmt.Println(i)
	}

	for i := range 5 {
		fmt.Println(i)
	}

	// iterate over collection
	numbers := []int{1, 2, 3, 4, 5, 6}
	for i, val := range numbers {
		fmt.Printf("index: %v, value: %v\n", i, val)
	}

	// while loop
	score := 87
	for score > 83 {
		fmt.Println(score)
		score--
	}

	// infinite loop
	// for{

	// }

	// continue and break
	for i := 1; i < 10; i++ {
		if i%2 == 0 {
			continue
		}
		fmt.Println("Odd Number:", i)
		if i == 5 {
			break
		}
	}

	rows := 5

	// Outer loop
	for i := 1; i <= rows; i++ {
		// inner loop for spaces
		for j := 1; j <= rows-i; j++ {
			fmt.Print(" ")
		}
		// inner loop for stars
		for k := 1; k <= 2*i-1; k++ {
			fmt.Print("*")
		}
		fmt.Println() // Move to next line
	}

Outer:
	for i := range 5 {
		for j := range 5 {
			if i == 3 && i == j {
				break Outer
			} else {
				fmt.Println(i, j)
			}
		}
	}

	sum := 0
	for {
		{
			sum += 10
			fmt.Println(sum)
			if sum == 50 {
				break
			}
		}
	}

	source := rand.NewSource(time.Now().UnixNano())
	random := rand.New(source)

	target := random.Intn(100) + 1

	fmt.Println("Welcome to the guessing game")
	fmt.Println("I have chosen a number between 1 and 100")
	fmt.Println("Can you guess what is it")

	var guess int
	for {
		fmt.Println("Enter your guess: ")
		fmt.Scanln(&guess) // stores the input inside the address of the variable

		if guess == target {
			fmt.Println("Congratulations you guessed the correct number")
			break
		}

		if guess < target {
			fmt.Println("Too low! Try guessing a higher number")
		}

		if guess > target {
			fmt.Println("Too high! Try guessing a lower number")
		}
	}

	// Operators

	// Logical Operators:

	// ! (logical NOT)
	// || (logical OR)
	// && (logical AND)

	// Bitwise Operators:

	// & (bitwise AND)
	// | (bitwise OR)
	// ^ (bitwise XOR)
	// &^ (bitwise, AND NOT)
	// << (left shift)
	// >> (right shift)

	// Comparison Operators:

	// == (equal)
	// != (not equal)
	// < (less than)
	// <= (less than or equal to)
	// > (greater than)
	// >= (greater than or equal to)

	// Conditional statements

	score = 85

	if score >= 90 {
		fmt.Println("Excellent")
	} else if score >= 75 {
		fmt.Println("Good")
	} else {
		fmt.Println("Average")
	}

	if score = 90; score >= 80 {
		fmt.Printf("Passed: %d\n", score)
	} else {
		fmt.Printf("Failed: %d\n", score)
	}

	if n := 10; n > 5 {
		fmt.Println(n)
	}

	// fmt.Println(n) // Compilation error as the declared variable is only accessible in the if else block

	day := "Saturday"

	switch day {
	case "Monday":
		fmt.Println("Start of week")
	case "Saturday", "Sunday":
		fmt.Println("Weekend")
	default:
		fmt.Println("Weekday")
	}

	// No need to write break
	// if we want a fallthrough

	x4 := 1
	switch x4 {
	case 1:
		fmt.Println("One")
		fallthrough
	case 2:
		fmt.Println("Two")
		fallthrough
	case 3:
		fmt.Println("Three")
		fallthrough
	default:
		fmt.Println("Default")
	}

	// Initialization in switch
	switch score := 82; {
	case score >= 90:
		fmt.Println("Excellent")
	case score >= 75:
		fmt.Println("Good")
	default:
		fmt.Println("Average")
	}

	// Go case expressions need not be compile-time constants

	switch score - 2 {
	case score - 2:
		fmt.Println("Sum matched")
	default:
		fmt.Println("No Match")
	}
	checkType(10)
	checkType("Hey")
	checkType(2.34)
	checkType([]int{1, 2, 3})
}

func checkType(x any) {
	switch x.(type) {
	case int:
		fmt.Println("It is an integer")
	case string:
		fmt.Println("It is a string")
	case bool:
		fmt.Println("It is a boolean")
	case float64:
		fmt.Println("It is a float")
	default:
		fmt.Println("Unknown Type")
	}
}
