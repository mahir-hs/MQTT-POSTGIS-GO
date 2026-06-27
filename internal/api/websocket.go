package api

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/yourusername/gps-tracker/internal/models"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		// TODO: Implement proper CORS check
		return true
	},
}

type WebSocketHub struct {
	clients    map[*WebSocketClient]bool
	broadcast  chan *models.LiveLocation
	register   chan *WebSocketClient
	unregister chan *WebSocketClient
	mu         sync.RWMutex
}

type WebSocketClient struct {
	hub      *WebSocketHub
	conn     *websocket.Conn
	send     chan *models.LiveLocation
	imei     string
	deviceID string
}

func NewWebSocketHub() *WebSocketHub {
	return &WebSocketHub{
		clients:    make(map[*WebSocketClient]bool),
		broadcast:  make(chan *models.LiveLocation, 256),
		register:   make(chan *WebSocketClient),
		unregister: make(chan *WebSocketClient),
	}
}

func (hub *WebSocketHub) Run() {
	for {
		select {
		case client := <-hub.register:
			hub.mu.Lock()
			hub.clients[client] = true
			hub.mu.Unlock()
			log.Printf("Client registered: %s", client.imei)

		case client := <-hub.unregister:
			hub.mu.Lock()
			if _, ok := hub.clients[client]; ok {
				delete(hub.clients, client)
				close(client.send)
			}
			hub.mu.Unlock()
			log.Printf("Client unregistered: %s", client.imei)

		case message := <-hub.broadcast:
			hub.mu.RLock()
			for client := range hub.clients {
				// Send to all clients (could be filtered by device later)
				select {
				case client.send <- message:
				default:
					// Client's send channel is full, skip
				}
			}
			hub.mu.RUnlock()
		}
	}
}

func (hub *WebSocketHub) ServeWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	client := &WebSocketClient{
		hub:  hub,
		conn: conn,
		send: make(chan *models.LiveLocation, 256),
	}

	hub.register <- client

	go client.readPump()
	go client.writePump()
}

func (c *WebSocketClient) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadDeadline(time.Time{})

	for {
		var msg map[string]string
		err := c.conn.ReadJSON(&msg)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		// Handle client messages (e.g., subscribe to device)
		if deviceID, ok := msg["device_id"]; ok {
			c.deviceID = deviceID
			log.Printf("Client subscribed to device: %s", deviceID)
		}
	}
}

func (c *WebSocketClient) writePump() {
	defer func() {
		c.conn.Close()
	}()

	for {
		select {
		case location, ok := <-c.send:
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}

			data, _ := json.Marshal(location)
			w.Write(data)

			if err := w.Close(); err != nil {
				return
			}
		}
	}
}

// BroadcastLocationUpdate sends a location update to all connected clients
func (hub *WebSocketHub) BroadcastLocationUpdate(location *models.LiveLocation) {
	select {
	case hub.broadcast <- location:
	default:
		log.Println("Broadcast channel full, dropping message")
	}
}
