package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	file, err := os.Create("example.txt")
	if err != nil {
		fmt.Println("Error: ", err)
	}
	defer file.Close() //close a file
	fmt.Println("Successfully created file")
	content := "Hello"
	_, errors := io.WriteString(file, content+"\n")
	if errors != nil {
		fmt.Println("Error while creating file", errors)
	}
	fmt.Println("Successfully added data in file")

	buffer := make([]byte, 1024)
	//Read data from files
	for {
		n, err := file.Read(buffer)
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Println("Error while reading file", err)
			return
		}
		// Process the read content
		fmt.Println(string(buffer[:n]))
	}

	content1, err1 := os.ReadFile("example.txt")
	if err1 != nil {
		fmt.Println("Error while reading file ", err1)
		return
	}
	fmt.Println(string(content1))
}
