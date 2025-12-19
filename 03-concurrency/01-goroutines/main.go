package main

import (
	"fmt"
	"time"
)

func printNumbers() {
	for i := 1; i <= 10; i++ {
		fmt.Println(i)
		time.Sleep(500 * time.Millisecond)
	}
}

func main() {
	go printNumbers()                           // Inicia uma go routine
	time.Sleep(2 * time.Second)                 // Aguarda 2 segundos
	fmt.Println("✅ Função principal terminada") // Se a função principal terminar antes da go routine, a go routine será interrompida
}
