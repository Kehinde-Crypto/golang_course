package main

import "fmt"

func main() {
    fmt.Println("\n'goto' statement example:")
    i := 0

MyLoopLabel: // This is a label
    if i < 3 {
        fmt.Println("Value is:", i)
        i++
        goto MyLoopLabel // Jump back to the label
    }
    fmt.Println("Loop finished.")
}