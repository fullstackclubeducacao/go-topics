package main

import (
	"fmt"
)

func main() {
	// Entrada
	nums := []int{2, 3, 4, 7, 1, 9, 10, 20, 30}

	// Etapa 1: Converter slice para canal
	dataChannel := sliceToChannel(nums)

	// Etapa 2: calcular quadrados dos números
	finalChannel := sq(dataChannel)

	// Etapa 3: Imprimir resultados
	for n := range finalChannel {
		fmt.Println("Etapa 3 - resultado:", n)
		// fmt.Println(n)
	}
	//Caminho Total
	// nums -> go routine sliceToChannel -> para cada elemento, envia para o dataChannel -> go routine sq pega cada elemento do dataChannel e envia para o finalChannel -> loop principal
}

func sq(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		for n := range in {
			fmt.Println("Etapa 2:", n)
			out <- n * n
			// time.Sleep(time.Second) //Somente para demonstrar a funcionalidade em sequência
		}
		close(out)
	}()
	return out
}

func sliceToChannel(nums []int) <-chan int {
	out := make(chan int)
	go func() {
		for _, n := range nums {
			fmt.Println("Etapa 1:", n)
			out <- n
		}
		close(out)
	}()
	return out
}
