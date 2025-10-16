package main

import (
	"fmt"
	"sync"
	"time"
)

func countDown(name string, n int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := n; i > 0; i-- {
		fmt.Println(name, i)
		time.Sleep(200 * time.Millisecond)
	}
}

func main() {
	var wg sync.WaitGroup
	workers := []struct {
		name string
		n    int
	}{
		{"worker-1", 3},
		{"worker-2", 5},
		{"worker-3", 7},
	}

	for _, w := range workers {
		wg.Add(1)
		go countDown(w.name, w.n, &wg)
	}

	wg.Wait()
	fmt.Println("main terminated")
}
