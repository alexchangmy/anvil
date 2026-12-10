package compilefail

import (
	"context"
	"github.com/alexchangmy/anvil/websocket"
)

func invalid(h *websocket.Hub, id websocket.MessageID) {
	_ = websocket.DisconnectConnection(context.Background(), h, id)
}
