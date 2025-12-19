package main

import (
	"context"
	"fmt"
)

// Define um tipo customizado para a chave (prática recomendada)
type ctxKey string

const RequestID ctxKey = "requestID"

// logOperation simula uma função de utilidade que precisa do ID para logs.
// Não utiliza concorrência, apenas acessa o valor do contexto.
// Regra de Ouro, Padrão! O context.Context deve ser o primeiro argumento de
// função que faça uso dele!
func logOperation(ctx context.Context, action string) {
	// 1. Tenta recuperar o valor do contexto.
	id := ctx.Value(RequestID)
	if id != nil {
		// 2. Conversão de tipo é necessária, mas omitida por brevidade aqui.
		fmt.Printf("[%v] - %s: Executando...\n", id, action)
	} else {
		fmt.Printf("[Sem ID] - %s: Executando...\n", action)
	}
}

func main() {
	// Cria o contexto pai sem valor
	ctxBase := context.Background()

	// 3. Cria um *novo* contexto (imutável) anexando o RequestID
	ctxComValor := context.WithValue(ctxBase, RequestID, "REQ-98765")

	fmt.Println("--- Chamada com Valor Propagado ---")
	logOperation(ctxComValor, "Processamento de Checkout")

	fmt.Println("\n--- Chamada sem o Valor ---")
	logOperation(ctxBase, "Processamento de Checkout")

	fmt.Println("Main: Encerrando.")
}
