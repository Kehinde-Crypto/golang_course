package main

import "fmt"

func loops(){
    
    days:= []string{"sunday" , "monday" , "tuesday" , "wednesday" , "thursday", "friday"}
    fmt.Println("all the days in the field")
    fmt.Println("\n'goto' statement example:")
    i := 0

MyLoopLabel: // This is a label
    if i < 3 {
        fmt.Println("Value is:", i)
        i++
        goto MyLoopLabel // Jump back to the label
    }
    fmt.Println("Loop finished.")
    for i:= range days {
        fmt.Println(days[i])
    }
    // the value
    for index , days := range days{
        fmt.Printf("index is %d and value is %s\n" , index , days)
    }
  wrongValue :=1 
    
  for wrongValue < 10{
         
     if wrongValue == 2{
        goto less
     }
    if wrongValue == 5{
            break
         }    

        fmt.Println("the value is :", wrongValue)
        wrongValue++
     }
     // for a goto statements that enables us to move to a particular number
     less:
     fmt.Println("jumping at learn code")

}
