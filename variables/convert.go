package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ConvertInput demonstrates reading input from the user.
func ConvertInput() {
	fmt.Println("Welcome to our pizza app")
	fmt.Println("Please enter the pizza rating:")
	// Take input from the user using bufio and store it in a variable
	reader := bufio.NewReader(os.Stdin)
	
	input, _ := reader.ReadString('\n')

	fmt.Println("You entered:", input)

	numRating, err := strconv.ParseFloat(strings.TrimSpace(input), 64)

	if err != nil {
		fmt.Println("Error parsing input:", err)
		return
	}else{
    fmt.Println("Parsed rating:", numRating + 1)
	}
	
	
}
