package main

import "fmt"

func main() {
	for i := 0; i < 10; i++ {
		fmt.Println("Number is :", i)
	}

	numbers := []int{1, 2, 3, 4, 5}
	for index, value := range numbers {
		fmt.Printf("Number at %d index is %d\n", index, value)
	}

	data := "Hello, world!"
	for index, char := range data {
		fmt.Printf("Index of Data is %d, and value is %c\n", index, char)
	}
}
