package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func main() {
	m := make(map[int]int)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	mu := sync.Mutex{}
	wg := &sync.WaitGroup{}

	wg.Add(1)
	go func(ctx context.Context, m map[int]int) {
		defer wg.Done()

		i := 0
		for {
			select {
			case <-ctx.Done():
				return
			default:
				mu.Lock()
				m[i] = i
				mu.Unlock()
				i++
				time.Sleep(10 * time.Millisecond)
			}

			i++
		}
	}(ctx, m)

	wg.Wait()

	mu.Lock()
	fmt.Println("Длина map:", len(m))
	fmt.Println("Пример данных:", m)
	mu.Unlock()

}
