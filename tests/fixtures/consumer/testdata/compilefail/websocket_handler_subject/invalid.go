package compilefail

import (
	"anvil.test/consumer/httpdto"
	"anvil.test/consumer/models"
	"anvil.test/consumer/realtime"
	"context"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/websocket"
)

var invalid = realtime.Inspect.Handle(func(context.Context, websocket.MessageContext[model.ID[models.Order], models.User], httpdto.OrderResponse) error {
	return nil
})
