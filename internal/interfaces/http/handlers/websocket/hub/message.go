package hub

// Message representa uma mensagem a ser enviada.
type Message struct {
	// Se Group for vazio, envia para todos.
	Group string
	// Se Role for definida, filtra por role.
	Role string
	Data []byte
}
