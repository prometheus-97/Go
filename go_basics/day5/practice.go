// package main

// import "fmt"

// func main() {
// 	x := 1
// 	defer fmt.Println("A", x)
// 	defer func() {
// 		fmt.Println("B", x)
// 	}()

// 	defer func(x int) {
// 		fmt.Println("B", x)
// 	}(x)

// 	for i := 0; i < 3; i++ {
// 		defer fmt.Println("C", i)
// 	}

// 	x = 10
// 	fmt.Println("D", x)

// 	// D 10
// 	// C 2
// 	// C 1
// 	// C 0
// 	// B 1 -> since x is in parameter it equals to 1 at the time of defer
// 	// B 10 -> not 1 because it is a closure so it reads at the time of execution and during that time x was 10
// 	// A 1
// }

package main

import (
	"fmt"
	"math"
)

// func main() {
// 	fmt.Println(analyze(1234)) // Positive true 10 4321
// 	fmt.Println(analyze(135))  // Positive false 9 531
// 	fmt.Println(analyze(-246)) // Negative true 12 -642
// 	fmt.Println(analyze(0))    // Zero true 0 0
// 	fmt.Println(analyze(1000)) // Positive true 1 1
// 	fmt.Println(analyze(9))    // Positive false 9 9
// 	fmt.Println(analyze(-123)) // Negative false 6 -321
// 	fmt.Println(analyze(808))  // Positive true 16 808

// 	fmt.Println(analyzePrimes(10, 30)) // 6 112 29
// 	fmt.Println(analyzePrimes(1, 10))  // 4 17 7
// 	fmt.Println(analyzePrimes(2, 2))   // 1 2 2
// 	fmt.Println(analyzePrimes(14, 16)) // 0 0 0
// 	fmt.Println(analyzePrimes(20, 50)) // 7 251 47
// 	fmt.Println(analyzePrimes(0, 1))   // 0 0 0
// 	fmt.Println(analyzePrimes(1, 2))   // 1 2 2
// 	fmt.Println(analyzePrimes(1, 100)) // 25 1060 97
// }

func main() {
	// fmt.Println("Start")

	// test()

	// fmt.Println("End")

	// // Start
	// // inside Function
	// // Third defer
	// // Second defer
	// // First defer
	// // End

	defer fmt.Println("Main: defer")

	fmt.Println("Main: start")

	A()

	fmt.Println("Main: end")

	// Main: start
	// A : start
	// B : start
	// C : start
	// C : defer 2
	// C : defer 1
	// B : defer 1
	// A : defer 2
	// A : defer 1
	// Main : defer
	// panic: Something went wrong
}

func A() {
	defer fmt.Println("A: defer 1")
	defer fmt.Println("A: defer 2")

	fmt.Println("A: start")

	B()

	fmt.Println("A: end")
}

func B() {
	defer fmt.Println("B: defer 1")

	fmt.Println("B: start")

	C()

	fmt.Println("B: end")
}

func C() {
	defer fmt.Println("C: defer 1")
	defer fmt.Println("C: defer 2")

	fmt.Println("C: start")

	panic("Something went wrong")

	fmt.Println("C: end")
}

func test() {
	defer fmt.Println("First defer")

	defer fmt.Println("Second defer")

	fmt.Println("Inside function")

	defer fmt.Println("Third defer")
}

func numType(x int) string {
	if x > 0 {
		return "Positive"
	} else if x < 0 {
		return "Negative"
	}
	return "Zero"
}

func isEven(x int) bool {
	return x%2 == 0
}

func sum(x int) int {
	sum := 0
	if x < 0 {
		x = -1 * x
	}
	for x > 0 {
		sum += x % 10
		x = x / 10
	}
	return sum
}

func reverse(x int) int {
	rev := 0
	isNegative := false
	if x < 0 {
		isNegative = true
		x = -1 * x
	}
	for x > 0 {
		digit := x % 10
		rev = rev*10 + digit
		x = x / 10
	}
	if isNegative {
		return -rev
	}
	return rev
}

func analyze(x int) (string, bool, int, int) {
	return numType(x), isEven(x), sum(x), reverse(x)
}

func isPrime(x int) bool {
	if x < 2 {
		return false
	}
	if x == 2 {
		return true
	}
	for i := 2; i <= int(math.Sqrt(float64(x))); i++ {
		if x%i == 0 {
			return false
		}
	}

	return true
}

func analyzePrimes(start int, end int) (int, int, int) {
	count := 0
	sum := 0
	largestPrime := 0
	for i := start; i <= end; i++ {
		if isPrime(i) {
			count++
			sum += i
			largestPrime = i
		}
	}

	return count, sum, largestPrime
}
