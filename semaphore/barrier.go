package main

import (
	"fmt"
	"strconv"
	"sync"
)

func barrier(n int) {
	var (
		count int
		mu    sync.Mutex
	)
	before := func(x string) {
		fmt.Printf("[%s] before task\n", x)
	}
	after := func(x string) {
		mu.Lock()
		count++
		fmt.Printf("\t[%s] count = %d\n", x, count)
		mu.Unlock()
	}
	barrier := make(chan struct{})
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			before(strconv.Itoa(i + 1))
			wg.Done()
			<-barrier
			after(strconv.Itoa(i + 1))
		})
	}
	wg.Wait()
	wg.Add(n)
	close(barrier)
	wg.Wait()
}
