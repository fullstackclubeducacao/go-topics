package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		timeToSleep := time.Duration(rand.Intn(5)) * time.Second
		fmt.Printf("Ch1 sleeping 💤 for %v seconds\n", timeToSleep)
		time.Sleep(timeToSleep)
		ch1 <- "📬 Message from ch1"
	}()

	go func() {
		timeToSleep := time.Duration(rand.Intn(5)) * time.Second
		fmt.Printf("Ch2 sleeping 💤 for %v seconds\n", timeToSleep)
		time.Sleep(timeToSleep)
		ch2 <- "📬 Message from ch2"
	}()

	var msg string

	for range 2 {
		select {
		case msg = <-ch1:
			fmt.Println(msg)
		case msg = <-ch2:
			fmt.Println(msg)
		}
	}

	fmt.Println("✅ Finished!")
}
