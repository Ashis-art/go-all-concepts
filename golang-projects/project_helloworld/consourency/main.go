package main

import (
	"fmt"
	"net/http"
	"sync"
)

func main() {
	// go greeter("Hello")
	// greeter(("World"))
	var wg sync.WaitGroup
	websiteList := []string{
		"https://lco.dev",
		"https://go.dev",
		"https://google.com",
		"https://fb.com",
		"https://github.com",
	}

	for _, web := range websiteList {
		getStatusCode(web, &wg)
		wg.Add(1)
	}
	wg.Wait()
}

// func greeter(s string) {
// 	// for i := 0; i < 6; i++ {
// 	// 	fmt.Println(s)
// 	// }
// }

func getStatusCode(endpoint string, wg *sync.WaitGroup) {
	defer wg.Done()
	res, err := http.Get(endpoint)
	if err != nil {
		fmt.Println("OPPS there is an error")
	} else {
		fmt.Printf("%d status code for %s\n", res.StatusCode, endpoint)
	}
}
