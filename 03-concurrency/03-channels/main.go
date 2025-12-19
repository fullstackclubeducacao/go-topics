package main

import (
	"fmt"
	"time"
)

func main() {
	ch := make(chan string) // Cria um canal

	go func() {
		time.Sleep(5 * time.Second)       // Simulando processamento
		ch <- "📬 Hello, World - Channel!" // Envia uma mensagem para o canal
	}()

	fmt.Printf("⏱️ Vai esperar por uma mensagem %v\n", time.Now().Format(time.RFC3339))
	msg := <-ch // Aguarda até receber a mensagem do canal bloqueando a execução do programa
	fmt.Println(msg)
	fmt.Printf("✅ Mensagem recebida %v\n", time.Now().Format(time.RFC3339))
}
