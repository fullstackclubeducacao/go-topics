package main

import (
	"fmt"
	"time"
)

// | Aspecto       | Canais Unbuffered                               | Canais Buffered                                            |
// | ------------- | ----------------------------------------------- | ---------------------------------------------------------- |
// | Sincronização | Comunicação síncrona, bloqueio no envio/receb.  | Comunicação assíncrona, bloqueio só em buffer cheio/vazio  |
// | Uso típico    | Garantir que o receptor e remetente sincronizem | Decouplar remetente e receptor; lidar com rajadas de dados |
// | Exemplo       | Handshake, seções críticas, evitar data races   | Pools de trabalho, controle de taxa, buffers temporários   |
// | Bloqueios     | Mais frequentes devido à sincronização imediata | Menos frequentes, até esgotar capacidade do buffer         |
// | Complexidade  | Mais simples de raciocinar                      | Requer cuidado para evitar deadlocks e dimensionar buffer  |

func main() {
	fmt.Println("🎬 Starting the Program...")
	// Unbuffered channel
	ch1 := make(chan int)
	go func() {
		time.Sleep(time.Second * 2)
		ch1 <- 1
		fmt.Println("📬 Sent to unbuffered channel")
	}()
	fmt.Println("✅ Received from unbuffered channel:", <-ch1)

	// Buffered channel
	ch2 := make(chan int, 2) //Canal com buffer de tamanho 2
	ch2 <- 1
	ch2 <- 2
	fmt.Printf("✅ Received from buffered channel: %d %d\n", <-ch2, time.Now().Unix())
	fmt.Printf("✅ Received from buffered channel: %d %d\n", <-ch2, time.Now().Unix())
}
