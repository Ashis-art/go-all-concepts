package main

import "fmt"

type Person struct {
	FirstName string
	LastName  string
	Age       int
}

type Contact struct {
	Email string
	Phone string
}

type Address struct {
	House string
	Area  string
	State string
}

type Employee struct {
	Person_Details Person
	Person_Contact Contact
	Person_Address Address
}

func main() {
	// var prince Person
	// fmt.Println("Prince person:", prince)
	// prince.FirstName = "Ashis"
	// prince.LastName = "Pradhan"
	// prince.Age = 25
	// fmt.Println("Prince person:", prince)

	// person1 := Person{
	// 	FirstName: "shib",
	// 	LastName:  "pradhan",
	// 	Age:       2,
	// }
	// fmt.Println("Prince person:", prince1)

	var employee1 Employee
	employee1.Person_Details = Person{
		FirstName: "shib",
		LastName:  "pradhan",
		Age:       2,
	}
	employee1.Person_Contact.Email = "abc@gmail.com"
	employee1.Person_Contact.Phone = "98976598"
	employee1.Person_Address = Address{
		House: "Abc",
		Area:  "Def",
		State: "Jkl",
	}

	fmt.Println("Prince person:", employee1)
}
