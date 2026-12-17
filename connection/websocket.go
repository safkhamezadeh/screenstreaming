package connection

import (
	"bytes"
	"fmt"
	"image/png"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	"github.com/safkhamezadeh/screenstreaming/capture"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func WsHandler(w http.ResponseWriter, r *http.Request) {
	// Upgrade the HTTP connection to a WebSocket connection
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println("Error upgrading:", err)
		return
	}
	defer conn.Close()
	// Listen for incoming messages and keep sending screenshots at 30 fps
	go listen(conn)
	go sendScreen(conn, 30.0)

}

func listen(conn *websocket.Conn) {
	for {

	}
}

func sendScreen(conn *websocket.Conn, width, height, interval int) error {
	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	defer ticker.Stop()

	var buf bytes.Buffer
	for range ticker.C {
		img, err := capture.Screenshot(width, height)
		if err != nil {
			log.Printf("screenshot: %v", err)
			continue
		}

		buf.Reset()
		if err := png.Encode(&buf, img); err != nil {
			log.Printf("png encode: %v", err)
			continue
		}

		if err := conn.WriteMessage(websocket.BinaryMessage, buf.Bytes()); err != nil {
			return fmt.Errorf("write: %w", err) // client gone, stop the loop
		}
	}
	return nil
}
