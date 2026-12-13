package main

import "fmt"

func producer(n int) <-chan int {
	ints := make(chan int)
	go func() {
		defer close(ints)
		for i := range n { // n events
			fmt.Printf("producing [%d]\n", i+1)
			ints <- i + 1
		}
	}()
	return ints
}

func consumer(ints <-chan int) {
	for i := range ints {
		fmt.Printf("consumed [%d]\n", i)
	}
}

func pcSimulation() {
	ints := producer(25)
	consumer(ints)
}
