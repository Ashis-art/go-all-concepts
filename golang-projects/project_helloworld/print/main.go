package main

import "fmt"

func main() {
	age := 25
	name := "Ashis"
	height := 5.8354123

	fmt.Println("age: ", age, " name: ", name, " height: ", height)
	fmt.Println("------------------------------------------------")

	fmt.Printf("Name is %s\n", name)
	fmt.Printf("Height is %.2f\n", height)
	fmt.Printf("age: %d name: %s height: %.2f", age, name, height)
}
