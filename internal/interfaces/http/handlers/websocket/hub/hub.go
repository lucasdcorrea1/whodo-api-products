// internal/interfaces/http/handlers/websocket/hub/hub.go
package hub

import "github.com/gorilla/websocket"

// Hub gerencia as conexões e o envio de mensagens.
type Hub struct {
	// Todos os clientes conectados
	Clients map[*Connection]bool
	// Canais para registro e remoção de conexões
	Register   chan *Connection
	Unregister chan *Connection
	// Canal para mensagens
	Broadcast chan Message
}

// NewHub cria uma nova instância do Hub.
func NewHub() *Hub {
	return &Hub{
		Clients:    make(map[*Connection]bool),
		Register:   make(chan *Connection),
		Unregister: make(chan *Connection),
		Broadcast:  make(chan Message),
	}
}

// Run inicia o loop principal do Hub.
func (h *Hub) Run() {
	for {
		select {
		case conn := <-h.Register:
			h.Clients[conn] = true
		case conn := <-h.Unregister:
			if _, ok := h.Clients[conn]; ok {
				delete(h.Clients, conn)
				conn.WS.Close()
			}
		case msg := <-h.Broadcast:
			for conn := range h.Clients {
				// Se um grupo foi especificado, envia apenas para conexões que estão nesse grupo.
				if msg.Group != "" {
					if !conn.Groups[msg.Group] {
						continue
					}
				}
				// Se uma role foi especificada, envia apenas para conexões com essa role.
				if msg.Role != "" {
					if conn.Role != msg.Role {
						continue
					}
				}
				if err := conn.WS.WriteMessage(websocket.TextMessage, msg.Data); err != nil {
					delete(h.Clients, conn)
					conn.WS.Close()
				}
			}
		}
	}
}
