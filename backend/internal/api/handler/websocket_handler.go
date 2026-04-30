package handler

import (
	"eagleeye/internal/pkg/errorx"
	"eagleeye/internal/pkg/response"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type WebSocketHandler struct {
	upgrader websocket.Upgrader
}

func NewWebSocketHandler() *WebSocketHandler {
	allowedOrigins := os.Getenv("WS_ALLOWED_ORIGINS")
	if allowedOrigins == "" {
		allowedOrigins = "http://localhost,https://localhost"
	}
	allowedList := strings.Split(allowedOrigins, ",")

	return &WebSocketHandler{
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
	}
}

func (h *WebSocketHandler) HandleWebSocket(c *gin.Context) {
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		response.Error(c, errorx.ErrInternal, "WebSocket升级失败")
		return
	}
	defer conn.Close()

	for {
		messageType, message, err := conn.ReadMessage()
		if err != nil {
			break
		}

		switch messageType {
		case websocket.TextMessage:
			conn.WriteJSON(gin.H{
				"type": "pong",
				"data": string(message),
			})
		default:
			break
		}
	}
}
