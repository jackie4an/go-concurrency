package main

import (
	"fmt"
	"sync"
)

func mutexBuf() {
	var count int
	work := func(x string) func() {
		return func() {
			count = count + 1
			fmt.Printf("[%s]: %d\n", x, count)
		}
	}

	a, b := work("a"), work("b")

	mu := make(chan struct{}, 1)
	var wg sync.WaitGroup

	wg.Go(func() {
		mu <- struct{}{}
		a()
		<-mu
	})
	wg.Go(func() {
		mu <- struct{}{}
		b()
		<-mu
	})
	wg.Wait()
}
