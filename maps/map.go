package main

import (
	"fmt"

)

func main() {
	fmt.Println("let go in maps")

	language := make(map[string]string)
	language["JS"] = "javascript"
	language["sol"] = "SOLIDITY"
	language["Go"] = "GOLANG"
	fmt.Println("list of all values", language)

	fmt.Println("JS list includes  ..." , language["JS"])
	// to be able to delete a value in the list
	// delete()
  // control flow in golang
	for key , value := range language{
		fmt.Println("for the key   is..." , key , value);
	}

}