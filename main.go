package main

import (
	"fmt"
	"net/http"

	"github.com/safkhamezadeh/screenstreaming/connection"
)

func main() {
	http.HandleFunc("/ws", connection.WsHandler)
	fmt.Println("WebSocket server started on :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}
