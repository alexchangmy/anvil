package compilefail

import (
	"anvil.test/consumer/httpdto"
	"anvil.test/consumer/models"
	"anvil.test/consumer/realtime"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/websocket"
)

func invalid(guard auth.Guard[models.User], scopes auth.AccessScopes[models.User]) {
	event := websocket.DefineOutgoing(realtime.UserInbox(guard, scopes), "updated", httpdto.UserResponseJSON())
	_ = websocket.Register(realtime.Orders, event.Registration())
}
