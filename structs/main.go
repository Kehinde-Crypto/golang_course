package main

import "fmt"

func main() {
	fmt.Println("welcome to golang")
	  kehinde := User{"browns", "kehinde@dev.com", true , 19}
		fmt.Println(kehinde)
		fmt.Printf("kehinde details include + %v\n" , kehinde)
}
type User struct{
	name  string
	Email  string
	Status  bool
	age    int
}
