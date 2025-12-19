package main

import (
	"fmt"
	"time"
)

func main() {
	ch := make(chan int)
	done := make(chan bool)

	go func() {
		// Mesmo que escrever: i := 0; i < 5; i++
		for i := range 5 {
			ch <- i
			time.Sleep(500 * time.Millisecond)
		}
		done <- true
	}()

	loop := true
	for loop { //Loop infinito
		select {
		case msg := <-ch:
			fmt.Println("📨 Received:", msg)
		case <-done:
			fmt.Println("✅ Finished!")
			loop = false
		}
	}

	fmt.Println("Processamento continua depois das goroutines...")
}
