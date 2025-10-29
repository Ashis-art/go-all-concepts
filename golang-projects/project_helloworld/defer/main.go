package main

import "fmt"

func add(a, b int) int {
	return a + b
}

func main() {
	fmt.Println("start")
	add := add(2, 3)
	defer fmt.Println("addition:", add) //lifo style, if more defer statement present in code
	fmt.Println("end")
}
