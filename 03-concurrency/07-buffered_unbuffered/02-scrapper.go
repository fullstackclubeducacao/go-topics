package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

func fetchURL(limiter chan bool, wg *sync.WaitGroup, url string) {
	defer wg.Done()
	limiter <- true // ocupa um slot no buffer (pode bloquear)
	defer func() {
		time.Sleep(time.Second)
		<-limiter
	}() // libera o slot após terminar

	resp, err := http.Get(url)
	if err == nil {
		fmt.Println(url, "Status:", resp.Status)
		resp.Body.Close()
	} else {
		fmt.Println(url, "Erro:", err)
	}
}

func main() {
	urls := []string{
		"https://www.fullstackclub.com.br",
		"https://www.github.com",
		"https://www.google.com",
		"https://www.microsoft.com",
		"https://www.stackoverflow.com",
		"https://www.hackerrank.com",
		"https://www.youtube.com",
		"https://www.amazon.com",
		"https://www.globo.com",
	}
	limiter := make(chan bool, 8) // permite no máximo 2 requisições simultâneas
	var wg sync.WaitGroup

	for _, url := range urls {
		wg.Add(1)
		go fetchURL(limiter, &wg, url)
	}

	wg.Wait()
	fmt.Println("Todas requisições concluídas.")
}
