package main

import "fmt"

func main() {
	fmt.Println("welcome to a function class")
	greeter()
	// greeterTwo()

	fmt.Println("the sum of the values are equal to", proAdder(1, 2, 3))

	result := adder(2, 3)
	fmt.Println("the result is ", result)

	proResult := proAdder(2, 4, 6)
	fmt.Println("the value is ", proResult)
}

// func greeterTwo()  {
// 	  fmt.Println("another greeter")
// }
// the integer outside are function signatures
func adder(val1 int, val2 int) int {
	return val1 + val2
}

func proAdder(values ...int) int {
	total := 0

	for _, val := range values {
		total += val
	}
	return total
}
func greeter() {
	fmt.Println("calling from the greeter")
}
