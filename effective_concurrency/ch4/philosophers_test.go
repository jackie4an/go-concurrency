package ch4_test

import (
	"testing"
	"time"

	"concurr/effective_concurrency/ch4"
)

func TestPhilosophers(t *testing.T) {
	var forks [5]chan struct{}
	for i := range forks {
		forks[i] = make(chan struct{}, 1)
		forks[i] <- struct{}{}
	}
	go ch4.Philosopher(0, forks[4], forks[0])
	go ch4.Philosopher(1, forks[0], forks[1])
	go ch4.Philosopher(2, forks[1], forks[2])
	go ch4.Philosopher(3, forks[2], forks[3])
	go ch4.Philosopher(4, forks[3], forks[4])
	time.Sleep(5 * time.Second)
}
