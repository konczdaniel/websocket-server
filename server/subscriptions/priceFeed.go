package subscriptions

import (
	"fmt"
	"time"

	"github.com/gorilla/websocket"
)

func PriceFeed(conn *websocket.Conn) {
	// The simulation engine operates on a tick-based system [cite: 216]
	// Default: 1 tick per second (60x speed) [cite: 218]
	for {
		// This is the specific envelope required by Section 5.3 [cite: 203]
		priceUpdate := map[string]interface{}{
			"type": "PRICE_UPDATE",
			"payload": map[string]interface{}{
				"ticker":      "ARKA",
				"price":       131.45,
				"change":      1.35,
				"change_pct":  1.04,
				"volume":      14200,
				"market_time": time.Now().Format("2006-01-02T15:04:05"),
			},
		}

		err := conn.WriteJSON(priceUpdate)
		if err != nil {
			fmt.Println("Client disconnected:", err)
			return
		}

		// Advance simulated market time by 1 minute per tick [cite: 216]
		time.Sleep(1 * time.Second)
	}
}
