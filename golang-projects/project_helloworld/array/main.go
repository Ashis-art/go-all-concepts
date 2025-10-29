package main

import "fmt"

func main() {
	fmt.Println("We are learning array in golang")

	var name [5]string
	name[0] = "Ashis"
	name[3] = "Andu"
	fmt.Println("Array elements are:", name)
	var numbers = [5]int{1, 2, 3, 4, 5}
	fmt.Println("Numers are:", numbers)
	fmt.Println("lenght:", len(numbers))
	fmt.Println("Numers at 2nd index:", numbers[2])
	// var price [5]int
	fmt.Printf("Values are %q\n", numbers)
}
