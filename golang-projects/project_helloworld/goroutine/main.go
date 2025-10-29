package main

import (
	"fmt"
	"time"
)

func sayHello() {
	fmt.Println("Hellow World!!")
	// time.Sleep(2000 * time.Millisecond)
	fmt.Println("sayHello function execution completed")
}

func sayHi() {
	fmt.Println("Hi Ashis!!")
	time.Sleep(1000 * time.Millisecond)
	fmt.Println("Hi function execution completed")
}

func main() {
	fmt.Println("Learning goroutine")
	go sayHello()
	go sayHi()
	time.Sleep(900 * time.Millisecond)
}
