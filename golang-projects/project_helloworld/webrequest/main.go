package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

func main() {
	fmt.Println("Learning a web request")
	res, err := http.Get("https://jsonplaceholder.typicode.com/todos/1")
	if err != nil {
		fmt.Println("Error getting response:", err)
		return
	}
	defer res.Body.Close()
	fmt.Printf("Type of response:%T\n", res) //*http.Response

	data, er := ioutil.ReadAll(res.Body)
	if er != nil {
		fmt.Println("Error getting data", er)
		return
	}
	fmt.Println("Data:", string(data))
}
