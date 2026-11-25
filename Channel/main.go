package main

import "fmt"

func main() {

	messages := make(chan string)

	go func() { messages <- "ping" }()
	msg := <-messages
	fmt.Println(msg)

	//Channel with buffer
	messages2 := make(chan string, 3)

	messages2 <- "buffered"
	messages2 <- "channel"
	messages2 <- "Fahad"

	fmt.Println(<-messages2)
	fmt.Println(<-messages2)
	fmt.Println(<-messages2)
}
