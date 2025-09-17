package main

import "fmt"

func main() {
	// fmt.Println("welcome to pointer in go")

	// var ptr *int 
	// fmt.Println("value of pointer is" , ptr)
	myNumber :=23

	var getVal = &myNumber


	fmt.Println(getVal)
		fmt.Println(*getVal)

		*getVal = *getVal * 2
		fmt.Println(getVal)
				fmt.Println(*getVal)

}