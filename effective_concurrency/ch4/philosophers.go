package ch4

import (
	"fmt"
	"math/rand/v2"
	"time"
)

func Philosopher(i int, leftFork, rightFork chan struct{}) {
	for {
		// think
		fmt.Printf("Philosopher %d is thinking\n", i)
		time.Sleep(time.Duration(rand.IntN(2)+1) * time.Second)
		// eat
		<-leftFork
		select {
		case <-rightFork:
			fmt.Printf("Philosopher %d is eating\n", i)
			time.Sleep(time.Duration(rand.IntN(2)+1) * time.Second)
			rightFork <- struct{}{}
		default:
		}
		leftFork <- struct{}{}
	}
}
