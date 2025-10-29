package main

import (
	"fmt"
	"sync"
)

func worker(i int, wg *sync.WaitGroup) {
	fmt.Printf("worker %d started\n", i)
	// some task is happening
	fmt.Printf("worker %d end\n", i)
	wg.Done()
}

func main() {
	// fmt.Println("Sync wait group learning")
	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1) //increase the wait group counter
		go worker(i, &wg)
	}
	wg.Wait()
	fmt.Println("worker task completed")
}
