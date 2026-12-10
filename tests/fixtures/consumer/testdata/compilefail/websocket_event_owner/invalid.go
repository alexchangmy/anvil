package compilefail

import (
	"anvil.test/consumer/httpdto"
	"anvil.test/consumer/models"
	"anvil.test/consumer/realtime"
	"context"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/websocket"
)

func invalid(hub *websocket.Hub, id model.ID[models.Order], guard auth.Guard[models.User], scopes auth.AccessScopes[models.User]) {
	other := websocket.DefineOutgoing(realtime.UserInbox(guard, scopes), "updated", httpdto.OrderResponseJSON())
	_, _ = websocket.Publish(context.Background(), hub, realtime.Orders, id, other, httpdto.OrderResponse{})
}
