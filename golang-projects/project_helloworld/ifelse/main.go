package main

import "fmt"

func main() {
	x := 20
	if x < 5 {
		fmt.Println("x is less than 5")
	} else if x > 4 && x < 10 {
		fmt.Println("x is greater than 4 and less than 10")
	} else {
		fmt.Println("x is greater than 10")
	}
}
