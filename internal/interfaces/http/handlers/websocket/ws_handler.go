package websocket

import (
	"log"
	"net/http"

	"gitlab.com/whodo-projects/saas/whodo-api/products/internal/interfaces/http/handlers/websocket/hub"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func WsHandler(h *hub.Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Exemplo: extrair grupo e role da query string
		group := c.Query("group")
		role := c.Query("role")

		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			log.Println("Erro no upgrade:", err)
			return
		}

		// Cria a conexão com metadados
		client := &hub.Connection{
			WS:     conn,
			Groups: make(map[string]bool),
			Role:   role,
		}
		if group != "" {
			client.Groups[group] = true
		}

		// Registra a conexão
		h.Register <- client

		// Leitura em loop (aqui, simplesmente descarte mensagens recebidas)
		go func() {
			defer func() {
				h.Unregister <- client
			}()
			for {
				if _, _, err := conn.ReadMessage(); err != nil {
					break
				}
			}
		}()
	}
}
