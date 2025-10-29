package main

import (
	"fmt"
	"strconv"
)

func main() {
	var num int
	num = 10
	// num += 5.67 //error
	var decNum float64 = float64(num)
	decNum += 5.67
	fmt.Println(decNum)
	str := strconv.Itoa(num)
	fmt.Printf("Type of num %T\n", str)

	number_str := "12345"
	int_num, _ := strconv.Atoi(number_str)
	fmt.Printf("Type od num_string: %T\n", int_num)

	num_str := "3.14"
	num_float, _ := strconv.ParseFloat(num_str, 64)
	fmt.Printf("Type of number string after float conv: %T\n", num_float)
}
