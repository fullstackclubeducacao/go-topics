package main

import (
	"context"
	"fmt"
	"math/rand"
	"time"
)

func worker(ctx context.Context, done chan bool) {
	dynamicSteps := rand.Intn(10)
	fmt.Printf("👷🏽 Worker started with %d steps\n", dynamicSteps)
	for range dynamicSteps {
		select {
		case <-ctx.Done():
			fmt.Println("👷🏽 Worker stopped due to timeout")
			done <- true //Informo que o processo terminou mesmo que foi por timeout.
			return
		default:
			fmt.Println("🔨 Working...")
			time.Sleep(1 * time.Second)
		}
	}
	fmt.Println("✅ Worker finished!")
	done <- true
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*2)
	defer cancel()
	done := make(chan bool)
	go worker(ctx, done)
	<-done // Esperando pelo worker terminar
	fmt.Println("✅ Main finished")
}
