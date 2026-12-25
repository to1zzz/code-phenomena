package main

import (
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup
	peace := make(chan struct{})

	for i := 0; i < 3; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for {
				select {
				case <-peace:
					return
				default:
					time.Sleep(time.Second)
				}
			}
		}()
	}

	time.Sleep(24 * time.Hour)
	close(peace)

	wg.Wait()
}
