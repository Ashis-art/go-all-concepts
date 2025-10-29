package main

import "fmt"

func main() {
	day := 3
	switch day {
	case 1:
		fmt.Println("Monday")
	case 2:
		fmt.Println("Tuesday")
	case 3:
		fmt.Println("Wednesday")
	case 4:
		fmt.Println("Thusday")
	default:
		fmt.Println("Invalid Day")
	}

	month := "January"
	switch month {
	case "January", "February", "March":
		fmt.Println("Winter")
	case "April", "May", "June":
		fmt.Println("Spring")
	default:
		fmt.Println("Other season")
	}

	temp := 10
	switch {
	case temp < 0:
		fmt.Println("freezing")
	case temp >= 0 && temp < 10:
		fmt.Println("Cold")
	case temp >= 10 && temp < 20:
		fmt.Println("Cool")
	default:
		fmt.Println("invalid")
	}
}
