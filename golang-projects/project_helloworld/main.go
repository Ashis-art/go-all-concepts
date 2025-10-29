package main

import (
	"fmt"
	"mylearning/myutil"
)

func main() {
	fmt.Println("From main function...Hello World")
	fmt.Println("--------------------------------")

	myutil.PrintMessage("Hellow World")

	var name string = "Ashis"
	fmt.Println(name)
	var version = "latest version" //it will consider version as string
	fmt.Println(version)
	var currency = 10 //integer type, you can also write - var currency int
	fmt.Println(currency)
	var dimension float64 = 89.74
	var decided bool = false
	fmt.Println(dimension)
	fmt.Println(decided)

	const pi = 3.14 //constant variable
	fmt.Println(pi)

	person := "Ashis Pradhan" //without var or const
	fmt.Println(person)

	var Public = "public variable, can be exported to other package directly"
	var private = "data is private, can not be exported outside"
	fmt.Println(Public)
	fmt.Println(private)
	//the above concept apply for fucntion name also
}
