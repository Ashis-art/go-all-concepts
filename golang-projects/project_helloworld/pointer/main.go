package main

import "fmt"

func changeValByRef(ptr *int) {
	*ptr *= 10
}

func main() {
	// var num int
	// num = 2

	// var ptr *int
	// ptr = &num

	// name := "Ashis"
	// ptr1 := &name

	// fmt.Println("Address of num is:", ptr)
	// fmt.Println("Address of num is:", ptr1)
	// fmt.Println("Data of num throught pointer is:", *ptr1)

	var pointer *int
	if pointer == nil {
		fmt.Println("Pointer is not assigned to anything")
	}

	num := 10
	changeValByRef(&num)
	fmt.Println("Num after modification:", num)
}
