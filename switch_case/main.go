package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main(){
 fmt.Println("welcome to switch case in go")
 rand.Seed(time.Now().UnixNano())
 diceNumber := rand.Intn(6) + 1
 fmt.Println("the value of the dice number", diceNumber)	
 
 switch diceNumber {
 case 1:
	 fmt.Println("the value if 1 and you can open")
 case 2:
	fmt.Println("you can move them")
	fallthrough
 default:
	fmt.Println("what is going on")
 }
}