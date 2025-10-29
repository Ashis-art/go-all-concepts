package main

import "fmt"

func main() {
	studentsGrades := make(map[string]int)
	studentsGrades["Ashis"] = 100
	studentsGrades["Shib"] = 99
	studentsGrades["Lalu"] = 98

	// for index, value := range studentsGrades {
	// 	fmt.Printf("Grade of %s is %d\n", index, value)
	// }
	fmt.Println("Grade of Lalu", studentsGrades["Lalu"])
	fmt.Println("Grade of Kalu", studentsGrades["Kalu"])

	studentsGrades["Lalu"] = 100
	delete(studentsGrades, "Lalu")

	// Checking if a key exists
	grades, exists := studentsGrades["Lalu"]
	fmt.Println("Grades of Lalu : ", grades)
	fmt.Println("Lalu exists : ", exists)
	// fmt.Println("Marks of David : ", studentGrades ["David"])
	Grades, Exists := studentsGrades["Shib"]
	fmt.Println("Shib exists : ", Grades)
	fmt.Println("Shib exists : ", Exists)

	person := map[string]int{
		"Alice":   90,
		"Bob":     85,
		"Charlie": 95,
	}

	for index, value := range person {
		fmt.Printf("Mark of %s is %d\n", index, value)
	}
}
