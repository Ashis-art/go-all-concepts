package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	// 	fmt.Println("hey, what is your name?")
	// 	var name string

	// 	fmt.Scan(&name)
	// 	fmt.Println("Hello, Mr.", name)
	reader := bufio.NewReader(os.Stdin)
	message, _ := reader.ReadString('\n')
	fmt.Println("Your message is", message)
}
