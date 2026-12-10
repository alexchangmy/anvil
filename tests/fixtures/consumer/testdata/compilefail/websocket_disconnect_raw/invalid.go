package compilefail

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/realtime"
	"context"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/websocket"
)

func invalid(h *websocket.Hub, g auth.Guard[models.User], u models.User) {
	_ = realtime.Orders
	_ = websocket.DisconnectSubject(context.Background(), h, g, u.ID)
}
