package main

import (
	"fmt"
	"sync"
)

func main() {
	var mu sync.Mutex
	wg := &sync.WaitGroup{}

	s := []int{2, 4, 6, 8, 10}
	sum := 0

	wg.Add(1)
	go func(s []int) {
		mu.Lock()
		defer mu.Unlock()
		for i := 0; i < len(s); i++ {
			sum += s[i] * s[i]
		}

		wg.Done()
	}(s)

	wg.Wait()

	fmt.Printf("Сумма квадратов элементов последовательности s: %d", sum)
}
