package main

import "time"

func main() {
	her := make(chan struct{})
	him := make(chan struct{})

	go func() { 
		for i := 0; i < 9; i++ {
			her <- struct{}{}
			<-him
			time.Sleep(time.Duration(9-i) * 20 * time.Millisecond)
		}
		select {} 
	}()

	go func() { 
		for i := 0; i < 9; i++ {
			<-her
			him <- struct{}{}
			time.Sleep(time.Duration(9-i) * 20 * time.Millisecond)
		}
		panic("climax") 
	}()

	select {} 
}
