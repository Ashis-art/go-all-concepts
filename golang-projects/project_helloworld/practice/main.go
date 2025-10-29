package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	//Enter your code here. Read input from STDIN. Print output to STDOUT
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter a string: ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input) // remove newline and spaces

	even := ""
	odd := ""

	for i, ch := range input {
		if i%2 == 0 {
			even += string(ch)
		} else {
			odd += string(ch)
		}
	}

	fmt.Println(even, odd)
}
