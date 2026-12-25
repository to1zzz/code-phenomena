package main

import (
	"sync"
	"time"
)

func main() {
	a, b := make(chan time.Duration), make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		defer close(a)
		for d := 240 * time.Millisecond; d > 18*time.Millisecond; d -= d / 9 {
			a <- d
			<-b
		}
	}()

	go func() {
		defer wg.Done()
		for d := range a {
			time.Sleep(d)
			b <- struct{}{}
		}
	}()

	wg.Wait()
}
