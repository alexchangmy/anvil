package compilefail

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/realtime"
	"context"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/websocket"
)

func invalid(g auth.Guard[models.User], scopes auth.AccessScopes[models.User]) {
	_ = context.Background()
	out := websocket.RawOutgoing(realtime.UserInbox(g, scopes), "raw")
	_ = websocket.RawIncoming(realtime.Orders, "raw").Relay(out)
}
