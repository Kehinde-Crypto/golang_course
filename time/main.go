package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("welcome to the time value")

	processTime := time.Now()
	fmt.Println("the time now is", processTime)

	fmt.Println(processTime.Format("01-02-2006 Monday 15:04:05 PM"))
// to create a data use the
	createDate := time.Date(2027 , time.April , 10 , 25 , 25 , 0 , 0 , time.UTC)
	 fmt.Println(createDate);
	 fmt.Println(createDate.Format("05-02-2005 Monday"))
   
}