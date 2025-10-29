package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
)

type Todo struct {
	UserID    int    `json:"userId"`
	Id        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

func performGetRequest() {
	res, err := http.Get("https://jsonplaceholder.typicode.com/todos/1")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		fmt.Println("Error in getting status", res.Status)
		return
	}

	data, err_data := ioutil.ReadAll(res.Body)
	if err_data != nil {
		fmt.Println("Error:", err_data)
		return
	}

	fmt.Println("String of data:", string(data))

	var todo Todo
	err2 := json.Unmarshal(data, &todo)
	if err2 != nil {
		fmt.Println("Error decoding JSON:", err2)
		return
	}

	fmt.Println("Todo:", todo)
	fmt.Println("Title response:", todo.Title)
	fmt.Println("Completed response:", todo.Completed)
}

func performPostRequest() {
	todo := Todo{
		UserID:    23,
		Title:     "Prince Kumar",
		Completed: true,
	}

	// Convert the Todo struct to JSON
	jsonData, err := json.Marshal(todo)
	if err != nil {
		fmt.Println("Error marshalling : ", err)
		return
	}
	// convert json data to string
	jsonString := string(jsonData)
	// convert string data to reader
	jsonReader := strings.NewReader(jsonString)

	myUrl := "https://jsonplaceholder.typicode.com/todos"
	res, err := http.Post(myUrl, "application/json", jsonReader)

	if err != nil {
		fmt.Println("Error sending request : ", err)
		return
	}
	defer res.Body.Close()
	// data, _ := ioutil.ReadAll(res.Body)
	// fmt.Println("Response: ", string(data))

	fmt.Println("Response:", res.Status)
}

func main() {
	fmt.Println("Learning crud")
	performGetRequest()
}
