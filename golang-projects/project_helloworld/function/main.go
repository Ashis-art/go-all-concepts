package main

import "fmt"

func simpleFunction() {
	fmt.Println("inside simple function")
}

func add(a, b int) int {
	return a + b
}

func sum(a int, b int) (result int) {
	result = a + b
	return
}

func main() {
	fmt.Println("we are learning function in GoLang")
	simpleFunction()

	ans := add(3, 4)
	fmt.Println("the addition result is:", ans)
}
