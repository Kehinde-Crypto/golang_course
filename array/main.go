package main

import "fmt"

func main() {
	fmt.Println("welcome to array in go")

	var fruitList [4]string
	fruitList[0] = "apple"
	fruitList[1] = "pineapple"
	fruitList[2] = "peach"
	fmt.Println("fruit list is ", fruitList)
	fmt.Println("fruit list is ", len(fruitList))

	var vegList = [2]string{"potato", "bbbb"}
	fmt.Println("........", vegList)
}
