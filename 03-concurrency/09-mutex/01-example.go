package main

import (
	"fmt"
	"time"
)

// Comando para executar o programa com detecção de race condition:
// go run -race {nome do arquivo}

var counter = 0

func increment() {
	for i := 0; i < 1000; i++ {
		counter++ // Não é seguro! Race condition
	}
}

func main() {
	for i := 0; i < 5; i++ {
		go increment()
	}
	time.Sleep(200 * time.Millisecond)
	fmt.Println("Expected 5000, got:", counter)
}
