package main

import (
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup
	for i := 0; i < 128; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			buf := make([]byte, (n%7+1)*64)
			_ = buf
			time.Sleep(time.Duration(n%5+1) * time.Millisecond)
		}(i)
	}
	wg.Wait()
}
