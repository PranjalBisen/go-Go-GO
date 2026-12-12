package main
import (
	"fmt"
	"sync"
)

func main() {
	mp := make(map[int]int)
	var mu sync.Mutex
	var wg sync.WaitGroup

	wg.Add(2) // Expecting 2 goroutines to finish
	go increaseCount(mp, &mu, &wg)
	go increaseCount(mp, &mu, &wg)

	wg.Wait() // Blocks until both call wg.Done()
	fmt.Println("Final value:", mp[5])
}

func increaseCount(mp map[int]int, mu *sync.Mutex, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := 0; i < 1000; i++ {
		mu.Lock()
		mp[5]++
		mu.Unlock()
	}
}