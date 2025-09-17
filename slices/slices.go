package main

import (
	"fmt" 
 "sort" 
)

func main() {
	fmt.Println("...hi")
   var fruitList = []string{"Apple", "fila"}
 fmt.Printf("Type of fruit list is %T\n", fruitList)
    fruitList = append(fruitList, "mango ", "pawpaw")
	  fmt.Println(fruitList)
	fruitList = fruitList[1:]
	  fmt.Println(fruitList)
	  // new and make key word for memory management
	 highScores := make([] int , 4)

	 highScores[0] = 234
	 highScores[1] = 335
	 highScores[2] = 204
	 highScores[3] = 134
	 highScores = append(highScores, 444)
	 fmt.Println("print .......", highScores)
     sort.Ints(highScores)
		 fmt.Println(highScores)

// remove a 

	}