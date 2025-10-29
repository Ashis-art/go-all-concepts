package main

import (
	"fmt"
	"time"
)

func main() {
	currentTime := time.Now()
	fmt.Println("Current time:", currentTime)
	fmt.Printf("Data type of current time:%T\n", currentTime)

	formatted := currentTime.Format("02-01-2006")
	formatted_day := currentTime.Format("02-01-2006,Monday")
	formatted_day_time := currentTime.Format("02-01-2006,Monday,15:04:05")
	fmt.Println("Formatted time:", formatted)
	fmt.Println("Formatted time:", formatted_day)
	fmt.Println("Formatted time:", formatted_day_time)

	formatted_date := currentTime.Format("2006/01/02")
	fmt.Println(formatted_date)

	formatted_day_time_ampm := currentTime.Format("02-01-2006,Monday,03:04:05") //03:04 PM or 15:04 PM you can add this also
	fmt.Println(formatted_day_time_ampm)

	layout_str := "2006-01-02"
	dateStr := "2023-11-25"
	formatted_time, _ := time.Parse(layout_str, dateStr)
	fmt.Println("Formatted time:", formatted_time)

	// add 1 more day in currentTime
	new_date := currentTime.Add(24 * time.Hour)
	fmt.Println(new_date)
}
