func main() {
	go func() {
		for {
			runtime.GC()
		}
	}()
	select {}
}
