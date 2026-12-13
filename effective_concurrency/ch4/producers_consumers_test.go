package ch4_test

import (
	"sync"
	"testing"
	"time"

	"concurr/effective_concurrency/ch4"
)

func TestProd(t *testing.T) {
	data := make(chan int)
	done := make(chan struct{})
	var (
		producers sync.WaitGroup
		consumers sync.WaitGroup
	)
	for i := range 10 {
		producers.Go(func() {
			ch4.Producer(i, done, data)
		})
	}
	for i := range 10 {
		consumers.Go(func() {
			ch4.Consumer(i, data)
		})
	}
	time.Sleep(1 * time.Second)
	close(done)
	producers.Wait()
	close(data)
	consumers.Wait()
}
