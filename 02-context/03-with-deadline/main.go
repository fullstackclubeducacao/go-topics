package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// 1. Define o prazo para daqui a 1 milissegundo (quase instantâneo)
	deadline := time.Now().Add(200_000 * time.Millisecond)
	// deadline := time.Now().AddDate(0, 0, 1) //Adicionando anos, meses, dias
	// deadline := time.Date(2025, 12, 31, 23, 59, 59, 0, time.UTC) // Data exata

	// 2. Cria um contexto que será cancelado exatamente nesse horário
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()

	fmt.Printf("Main: Contexto criado com deadline em: %s\n", deadline.Format("15:04:05.000"))

	// 3. Simula uma espera de 1 segundo para o deadline ser atingido
	time.Sleep(1 * time.Second)

	// fmt.Println("Main: Deadline ultrapassado. Verificando status...")

	if ctx.Err() != nil {
		fmt.Printf("Status do Contexto. Erro: %v\n", ctx.Err())
		// O erro deve ser context.DeadlineExceeded
	} else {
		fmt.Println("Erro: O deadline não foi atingido.")
	}
}
