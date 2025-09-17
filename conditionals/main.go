package main

import "fmt"

func main() {
	fmt.Println("hello everyone")
	loginCount := 25
		var result string

	 if loginCount < 10 {
		result = "register_user"
	 }else if loginCount > 10{
		  result = "watch out"
	 }else {
		 result = "exactly 10 login count"
	 }

	 fmt.Println(result)
	 
	 if 9 % 2 == 0{
		 fmt.Println("number is even")
	 }else{
		fmt.Println("number is odd")
	 }
  // we syntax handling
	if num := 3; num < 10{
		fmt.Println("num is less than 10")
	}else {
		fmt.Println("num is not less than 10")
	}
}