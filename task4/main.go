package main

import (
	"fmt"
	"sync"
)

func main() {
	data := []int{1, 2, 3, 4, 5}

	ch1 := make(chan int)
	ch2 := make(chan int)

	wg := &sync.WaitGroup{}

	wg.Add(1)
	go func() {
		defer wg.Done()
		for _, v := range data {
			ch1 <- v
		}
		close(ch1)
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for v := range ch1 {
			ch2 <- v * 2
		}
		close(ch2)
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for v := range ch2 {
			fmt.Println(v)
		}
	}()

	wg.Wait()
}
