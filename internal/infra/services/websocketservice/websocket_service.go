// internal/infra/services/websocketservice/websocketservice.go
package websocketservice

import "gitlab.com/whodo-projects/saas/whodo-api/products/internal/interfaces/http/handlers/websocket/hub"

type WebSocketService struct {
	Hub *hub.Hub
}

func NewWebSocketService(h *hub.Hub) *WebSocketService {
	return &WebSocketService{Hub: h}
}

// Publish envia uma mensagem para todos os clientes ou para um grupo/role específico.
func (s *WebSocketService) Publish(group, role string, data []byte) {
	s.Hub.Broadcast <- hub.Message{
		Group: group,
		Role:  role,
		Data:  data,
	}
}
