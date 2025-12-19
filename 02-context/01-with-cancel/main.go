package main

import (
	"context"
	"fmt"
	"time"
)

func main() {
	// Cria um contexto que podemos cancelar manualmente
	ctx, cancel := context.WithCancel(context.Background())
	// Garante que o recurso de cancelamento seja liberado
	defer cancel()

	fmt.Println("Status Inicial do Contexto. Erro:", ctx.Err())

	time.Sleep(1 * time.Second)

	// 1. Chamada explícita ao cancel()
	// cancel()
	// fmt.Println("Main: O cancel() foi chamado.")

	// 2. Verifica o status do contexto após o cancelamento
	if ctx.Err() != nil {
		fmt.Printf("Status Final do Contexto. Erro: %v\n", ctx.Err())
		// O erro deve ser context.Canceled
	} else {
		fmt.Println("O programa finalizou sem cancelar o contexto.")
	}
}
