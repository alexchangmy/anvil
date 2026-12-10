package compilefail

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/realtime"
	"context"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/websocket"
)

func invalid(h *websocket.Hub, g auth.Guard[models.User]) {
	_ = realtime.Orders
	_, _ = websocket.Diagnose(context.Background(), h, g, func(context.Context, models.Order) error { return nil })
}
