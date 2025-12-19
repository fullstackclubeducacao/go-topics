package main

import "fmt"

func main() {
	// 1. fmt.Print - Imprime sem espaços ou quebra de linha
	fmt.Print("Olá", "Mundo")
	fmt.Print("!")
	// fmt.Print("\n---\n")

	// 2. fmt.Println - Adiciona espaços entre os elementos e quebra de linha
	fmt.Println("\n---") // Quebra de linha manual para separar
	fmt.Println("Olá", "Mundo", "de novo")
	fmt.Println("Fim da linha")
}
