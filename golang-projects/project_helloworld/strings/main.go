package main

import (
	"fmt"
	"strings"
)

func main() {
	data := "apple,orange,mango,banana"
	parts := strings.Split(data, ",")
	fmt.Println(parts)

	str := "one two two three one"
	count := strings.Count(str, "two")
	fmt.Println(count)

	str1 := " Hello "
	trimmed_str := strings.TrimSpace(str1)
	fmt.Println(trimmed_str)

	str2 := "Hi"
	str3 := "Hello"
	str4 := strings.Join([]string{str2, str3}, ", ")
	fmt.Println(str4)
}
