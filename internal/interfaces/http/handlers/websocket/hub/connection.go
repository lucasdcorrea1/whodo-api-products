// internal/interfaces/http/handlers/websocket/hub/connection.go
package hub

import "github.com/gorilla/websocket"

// Connection representa uma conexão WebSocket com metadados.
type Connection struct {
	WS     *websocket.Conn
	Groups map[string]bool // Ex: "board:123", "team:marketing", etc.
	Role   string          // Ex: "admin", "user", etc.
}
