package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	fmt.Println("hello")

	text := "This value is going to be used as = kehinde@gmail.com"

	file, err := os.Create("./myLogoFile.txt")
	if err != nil {
		panic(err)
	}

	length, err := io.WriteString(file, text)
	if err != nil {
		panic(err)
	}
	fmt.Println("the length is:", length)
	file.Close()

	// call readFile
	readFile("./myLogoFile.txt")
}

func readFile(filename string) {
	databyte, err := os.ReadFile(filename) // use os.ReadFile instead of ioutil
	if err != nil {
		panic(err)
	}
	fmt.Println("text data inside the file is \n", string(databyte))
}
