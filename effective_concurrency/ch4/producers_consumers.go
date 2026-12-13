package ch4

import (
	"fmt"
	"math/rand/v2"
	"time"
)

func Producer(i int, done <-chan struct{}, out chan<- int) {
	for {
		v := rand.IntN(20)
		time.Sleep(time.Duration(rand.IntN(1000)) * time.Microsecond)
		select {
		case <-done:
			return
		case out <- v:
		}
		fmt.Printf("Producer %d sent %d\n", i, v)
	}
}

func Consumer(i int, in <-chan int) {
	for v := range in {
		fmt.Printf("Consumer %d received %d\n", i, v)
	}
}
