package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// Define um prazo limite de apenas 1 milissegundo
	ctx, cancel := context.WithTimeout(context.Background(), 200_000*time.Millisecond)
	// Essencial para liberar os recursos do contexto
	defer cancel()

	fmt.Println("Main: Contexto criado com timeout de 1ms.")

	// 1. Simula uma espera para *garantir* que o timeout expire
	time.Sleep(1 * time.Second)

	fmt.Println("Main: Timeout de 1ms provavelmente expirou. Verificando...")

	// 2. Verifica o status do contexto
	if ctx.Err() != nil {
		fmt.Printf("Status do Contexto. Erro: %v\n", ctx.Err())
		// O erro deve ser context.DeadlineExceeded
	} else {
		fmt.Println("O programa finalizou sem atingir o timeout.")
		// <-ctx.Done()
	}

	// 3. Verifica o canal Done(). Como não estamos em um select, verificamos se ele está fechado.
	select {
	case <-ctx.Done():
		fmt.Println("Confirmação: O canal Done() foi fechado.")
	default:
		fmt.Println("Confirmação: O canal Done() ainda está aberto.")
	}
}
