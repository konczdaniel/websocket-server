package main

import (
	"fmt"
	"log"
	"time"

	"github.com/gorilla/websocket"
)

func main() {
	conn, _, err := websocket.DefaultDialer.Dial("ws://127.0.0.1:8080/ws", nil)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	// 1. Receive the initial 'CONNECTED' message
	var initMsg map[string]interface{}
	conn.ReadJSON(&initMsg)
	fmt.Println("Server Status:", initMsg["type"])

	// 2. Send the SUBSCRIBE request
	subscribe := map[string]string{
		"type":    "SUBSCRIBE",
		"channel": "PRICE_FEED",
	}
	fmt.Println("Sending subscription request...")
	conn.WriteJSON(subscribe)

	// 3. Listen for the continuous feed
	for {
		var feed map[string]interface{}
		err := conn.ReadJSON(&feed)
		if err != nil {
			fmt.Println("Feed stopped:", err)
			break
		}
		fmt.Printf("[%s] Incoming: %+v\n", time.Now().Format("15:04:05"), feed)
	}
}
