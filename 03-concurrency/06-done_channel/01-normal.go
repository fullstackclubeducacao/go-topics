package main

import (
	"fmt"
	"math/rand"
	"time"
)

func worker(done chan bool) {
	dynamicSteps := rand.Intn(10)
	fmt.Printf("👷🏽 Worker started with %d steps\n", dynamicSteps)
	// for i := 0; i < dynamicSteps; i++
	for range dynamicSteps {
		fmt.Println("🔨 Working...")
		time.Sleep(1 * time.Second)
	}
	fmt.Println("✅ Worker finished!")
	done <- true
}

func main() {
	done := make(chan bool)
	go worker(done)
	<-done // Esperando pelo worker terminar
	fmt.Println("✅ Main finished")
}
