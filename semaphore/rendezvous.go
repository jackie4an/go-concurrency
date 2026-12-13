package main

import (
	"fmt"
	"sync"
)

/*
thread A:				thread B:
1 a1						1 b1
2 a2						2 b2

goal: a1 < b2 and b1 < a2
*/
func rendezvousUnbuf() {
	work := func(x string) func() {
		return func() {
			fmt.Println(x)
		}
	}

	a1, a2 := work("a1"), work("a2")
	b1, b2 := work("b1"), work("b2")

	sem := make(chan struct{})
	var wg sync.WaitGroup

	wg.Add(2)
	go func() {
		a1()
		sem <- struct{}{}
		a2()
		wg.Done()
	}()
	go func() {
		b1()
		<-sem
		b2()
		wg.Done()
	}()
	wg.Wait()
}

func rendezvousBuf() {
	work := func(x string) func() {
		return func() {
			fmt.Println(x)
		}
	}

	a1, a2 := work("a1"), work("a2")
	b1, b2 := work("b1"), work("b2")

	a1Happened := make(chan struct{}, 1)
	b1Happened := make(chan struct{}, 1)
	var wg sync.WaitGroup

	wg.Add(2)
	go func() {
		a1()
		a1Happened <- struct{}{}
		<-b1Happened
		a2()
		wg.Done()
	}()
	go func() {
		b1()
		b1Happened <- struct{}{}
		<-a1Happened
		b2()
		wg.Done()
	}()
	wg.Wait()
}
