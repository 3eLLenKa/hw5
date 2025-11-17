package main

import (
	"bufio"
	"context"
	"fmt"
	"math/rand"
	"os"
	"sync"
	"time"
)

func main() {
	r := bufio.NewReader(os.Stdin)

	var n int
	fmt.Fscan(r, &n)

	ch := make(chan int)

	wg := &sync.WaitGroup{}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	wg.Add(1)
	go func(ctx context.Context) {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				close(ch)
				return
			case ch <- rand.Intn(100):
			}
			time.Sleep(300 * time.Millisecond)
		}
	}(ctx)

	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(ctx context.Context, ch chan int, id int) {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					fmt.Println("Воркер", id, "завершил работу")
					return
				case num, ok := <-ch:
					if !ok {
						fmt.Println("Воркер", id, "завершил работу")
						return
					}
					fmt.Println("Воркер", id, "вывел:", num)
				}

				time.Sleep(300 * time.Millisecond)
			}
		}(ctx, ch, i+1)
	}

	wg.Wait()
}
