package main

import (
	"fmt"
	"math/rand"
	"strconv"
	"sync"
	"time"
)

func multiplex(n int) {
	var (
		count int
		mu    sync.Mutex
	)

	chill := func(x string) {
		now := time.Now()
		fmt.Printf("[%s] enter the club\n", x)
		time.Sleep(time.Duration(rand.Intn(5)+1) * time.Second)
		// critical section
		mu.Lock()
		count++
		fmt.Printf(
			"[%s] left the club after %s, count = %d\n",
			x,
			time.Since(now).Truncate(time.Second),
			count,
		)
		mu.Unlock()
	}

	var wg sync.WaitGroup
	room := make(chan struct{}, 3)
	for i := range n {
		wg.Go(func() {
			room <- struct{}{}
			chill("chiller" + strconv.Itoa(i+1))
			<-room
		})
	}
	wg.Wait()
}
