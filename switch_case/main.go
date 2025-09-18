package main

import (
	"fmt"
	"math/rand"
	 "time"
)

func main(){
 fmt.Println("welcome to switch case in go")
  rand.Seed(time.Now().UnixNano())
 diceNumber := rand.Intn(1000) + 1
 fmt.Println("the value of the dice number", diceNumber)	
 
 switch diceNumber {
 case 1:
	 fmt.Println("the value if 1 and you can open")
 case 2:
	fmt.Println("you can move them")
 case 3:
	fmt.Println("you can have the value if you do not move to 3")
 default:
	fmt.Println("what is going on")
 }
}