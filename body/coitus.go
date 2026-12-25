package main

func main() {
	a, b := make(chan struct{}), make(chan struct{})

	go func() {
		a <- struct{}{}          
		for { <-b; a <- struct{}{} }  
	}()

	go func() {
		<-a
		for i := 0; i < 9; i++ {
			b <- struct{}{}      
			<-a
		}
		panic("!")               
	}()

	select {}
}
