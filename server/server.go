package main

import (
	"fmt"
	"net/http"
	"time"

	"stock-exchange-ws/server/subscriptions"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// Struct matching your specific JSON format
type ConnectionEvent struct {
	Type             string    `json:"type"`
	PlatformID       string    `json:"platform_id"`
	ServerMarketTime time.Time `json:"server_market_time"`
}

func handleConnections(w http.ResponseWriter, r *http.Request) {
	conn, _ := upgrader.Upgrade(w, r, nil)
	defer conn.Close()

	// Initial Welcome
	welcome := ConnectionEvent{
		Type:             "CONNECTED",
		PlatformID:       "platform-xyz",
		ServerMarketTime: time.Now(),
	}
	conn.WriteJSON(welcome)

	for {
		var msg map[string]interface{}
		err := conn.ReadJSON(&msg)
		if err != nil {
			break
		}

		// Verify the subscription request
		if msg["type"] == "SUBSCRIBE" && msg["channel"] == "PRICE_FEED" {
			fmt.Println("Subscription verified. Starting live feed...")

			// Simulate live feed
			go subscriptions.PriceFeed(conn)

		}
	}
}

func main() {
	http.HandleFunc("/ws", handleConnections)
	fmt.Println("Server listening on :8080...")
	http.ListenAndServe(":8080", nil)
}
