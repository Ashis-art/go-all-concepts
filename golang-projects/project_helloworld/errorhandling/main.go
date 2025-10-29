package main

import "fmt"

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("denominator must not be zero")
	}
	return a / b, nil
}

// func divide(a, b float64) (float64, string) {
// 	if b == 0 {
// 		return 0, "denominator must not be zero"
// 	}
// 	return a / b, ""
// }

func main() {
	fmt.Println("Started error handling")
	// ans, _ := divide(10, 0) use _ if you do not want to display error
	ans, err := divide(10, 0)
	if err != nil {
		fmt.Println("Division by zero error")
	}
	// if err != "" {
	// 	fmt.Println("Division by zero error")
	// }
	fmt.Println("Division of two number", ans)
}
