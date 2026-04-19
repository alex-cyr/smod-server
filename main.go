package main

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
	"smod-mainframe/internal/accounting"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func smodBridge(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Upgrade Error:", err)
		return
	}
	defer conn.Close()

	log.Println("[INTEL]: Spatial terminal connected. Scaffolding active.")

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			log.Println("[DISCONNECT]: Terminal disconnected.")
			break
		}
		log.Printf("[1337 INTEL from s&box]: %s\n", msg)

		// Respond back to S&box terminal
		response := []byte(`{"event": "golang_ack", "action": "acknowledged", "target": "anon_0x9"}`)
		conn.WriteMessage(websocket.TextMessage, response)
	}
}

func main() {
	dbInfo := "postgres://postgres:smod@localhost:5432/postgres?sslmode=disable"

	// Initialize the Level 4 Triple-Entry Ledger via the robust Go connection package
	smodLedger, err := accounting.Connect(dbInfo)
	if err != nil {
		log.Fatalf("[CRITICAL]: Could not connect to Postgres DB. Make sure Docker container 1337-ledger is running. Error: %v\n", err)
	}
	defer smodLedger.DB.Close()

	http.HandleFunc("/ws", smodBridge)
	log.Println("Fatfire Smod R&D Backend Active on :1337")
	err = http.ListenAndServe(":1337", nil)
	if err != nil {
		log.Fatal("ListenAndServe Error:", err)
	}
}
