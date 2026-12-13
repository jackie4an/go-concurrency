package ch2_test

import (
	"log"
	"math/rand"
	"sync"
	"testing"
	"time"

	"concurr/effective_concurrency/ch2"
)

func TestQueue(t *testing.T) {
	var lock sync.Mutex
	fullCond := sync.NewCond(&lock)
	emptyCond := sync.NewCond(&lock)
	que := ch2.NewQueue(10)

	producer := func() {
		for {
			val := rand.Intn(200)
			lock.Lock()
			for !que.Enqueue(val) {
				log.Println("Queue is full")
				fullCond.Wait()
			}
			log.Println("wrote", val)
			lock.Unlock()
			emptyCond.Signal()
			time.Sleep(time.Duration(rand.Intn(1000)) * time.Millisecond)
		}
	}
	consumer := func() {
		for {
			lock.Lock()
			var v int
			for {
				var ok bool
				if v, ok = que.Deque(); !ok {
					log.Println("Queue is empty")
					emptyCond.Wait()
					continue
				}
				break
			}
			lock.Unlock()
			fullCond.Signal()
			time.Sleep(time.Duration(rand.Intn(1000)) * time.Millisecond)
			log.Println(v)
		}
	}

	for range 10 {
		go producer()
	}
	for range 10 {
		go consumer()
	}
	select {}
}
