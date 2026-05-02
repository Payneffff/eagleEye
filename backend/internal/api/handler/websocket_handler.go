package handler

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type clientInfo struct {
	conn     *websocket.Conn
	send     chan []byte
	userID   uint64
	username string
}

type WebSocketHandler struct {
	upgrader websocket.Upgrader
	clients  map[*clientInfo]bool
	mu       sync.RWMutex
	register chan *clientInfo
}

func NewWebSocketHandler() *WebSocketHandler {
	allowedOrigins := os.Getenv("WS_ALLOWED_ORIGINS")
	if allowedOrigins == "" {
		allowedOrigins = "http://localhost"
	}
	allowedList := strings.Split(allowedOrigins, ",")

	h := &WebSocketHandler{
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				origin := r.Header.Get("Origin")
				if origin == "" {
					return false
				}
				parsed, err := url.Parse(origin)
				if err != nil {
					return false
				}
				for _, allowed := range allowedList {
					trimmed := strings.TrimSpace(allowed)
					if trimmed == "" {
						continue
					}
					parsedAllowed, err := url.Parse(trimmed)
					if err != nil {
						if origin == trimmed {
							return true
						}
						continue
					}
					if parsed.Scheme == parsedAllowed.Scheme && parsed.Host == parsedAllowed.Host {
						return true
					}
				}
				return false
			},
		},
		clients:  make(map[*clientInfo]bool),
		register: make(chan *clientInfo),
	}

	go h.run()

	return h
}

func (h *WebSocketHandler) run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
		}
	}
}

func (h *WebSocketHandler) HandleWebSocket(c *gin.Context) {
	userID, _ := c.Get("user_id")
	username, _ := c.Get("username")

	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	client := &clientInfo{
		conn: conn,
		send: make(chan []byte, 256),
	}
	if userID != nil {
		client.userID = userID.(uint64)
	}
	if username != nil {
		client.username = username.(string)
	}

	h.register <- client

	go client.writePump()
	client.readPump(h)
}

func (c *clientInfo) readPump(h *WebSocketHandler) {
	defer func() {
		h.mu.Lock()
		delete(h.clients, c)
		h.mu.Unlock()
		c.conn.Close()
	}()

	c.conn.SetReadLimit(4096)

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			break
		}

		var msg map[string]interface{}
		if err := json.Unmarshal(message, &msg); err != nil {
			continue
		}

		msgType, _ := msg["type"].(string)
		switch msgType {
		case "ping":
			c.conn.WriteJSON(gin.H{"type": "pong", "timestamp": msg["timestamp"]})
		}
	}
}

func (c *clientInfo) writePump() {
	defer c.conn.Close()

	for message := range c.send {
		if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
			return
		}
	}
}

func (h *WebSocketHandler) Broadcast(msgType string, data interface{}) {
	message, err := json.Marshal(gin.H{"type": msgType, "data": data})
	if err != nil {
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for client := range h.clients {
		select {
		case client.send <- message:
		default:
			go func(c *clientInfo) {
				h.mu.Lock()
				delete(h.clients, c)
				h.mu.Unlock()
				close(c.send)
			}(client)
		}
	}
}
