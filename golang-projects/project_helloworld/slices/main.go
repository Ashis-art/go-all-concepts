package main

import "fmt"

func main() {
	numbers := []int{1, 2, 3, 4, 5}
	numbers = append(numbers, 7, 8, 9)
	// fmt.Println("numbers are:", numbers)
	// fmt.Printf("numbers data type : %T\n", numbers)

	// name := []string{}
	// fmt.Println("names :", name)
	// fmt.Println("names :", len(name))
	// fmt.Println("names :", cap(name))

	arr := make([]int, 3, 5) // 3 - length, 5 - capacity
	arr = append(arr, 10)
	arr = append(arr, 20)
	fmt.Println("Array using make's value:", arr)
	fmt.Println("Array using make's length:", len(arr))
	fmt.Println("Array using make's capacity:", cap(arr))
}
