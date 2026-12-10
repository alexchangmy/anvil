package compilefail

import (
	"anvil.test/consumer/httpdto"
	"anvil.test/consumer/models"
	"anvil.test/consumer/realtime"
	"context"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/websocket"
)

func invalid(hub *websocket.Hub, id model.ID[models.Order]) {
	_, _ = websocket.Publish(context.Background(), hub, realtime.Orders, id, realtime.OrderUpdated, httpdto.UserResponse{})
}
