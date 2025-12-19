package main

import (
	"fmt"
	"sync"
	"time"
)

// Função que simula o trabalho de uma goroutine
func worker(id int, wg *sync.WaitGroup) {
	// 1. **DEFER wg.Done()**: Garante que o contador
	//    diminua em 1 assim que esta goroutine terminar,
	//    independentemente de ocorrer um erro.
	defer wg.Done()

	fmt.Printf("👷🏽 Worker %d\n", id)

	// Simula algum trabalho demorado
	time.Sleep(time.Duration(id) * time.Second)

	fmt.Printf("✅ Worker %d finished\n", id)
}

func main() {
	// 1. Inicializa o WaitGroup
	var wg sync.WaitGroup

	// Definimos quantas goroutines vamos esperar
	const numPartes = 3

	fmt.Println("🎬 Starting the Program...")

	// 2. **wg.Add(N)**: Informa ao WaitGroup para esperar N goroutines.
	wg.Add(numPartes)

	// Inicia as goroutines
	for i := 1; i <= numPartes; i++ {
		// Inicia uma goroutine para cada parte, passando a referência do wg
		go worker(i, &wg)
	}

	// 3. **wg.Wait()**: O programa principal BLOQUEIA aqui.
	// Ele não avançará até que o contador do wg chegue a zero (ou seja,
	// até que 'Done()' tenha sido chamado 3 vezes).
	fmt.Println("\n⏳ Main is waiting for all parts to finish...")
	wg.Wait()

	// Esta linha só será executada após todas as 3 goroutines concluírem
	fmt.Println("\n🎉 All Parts have been Completed! The Program can proceed.")
}
