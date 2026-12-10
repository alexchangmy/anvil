package compilefail

import (
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/websocket"
)

func invalid(h *websocket.Hub, g auth.Guard[models.User], o models.Order) {
	_ = websocket.DisconnectSubject(context.Background(), h, g, orm.IdentityOf(models.Orders.Table, models.Orders.Key()).ReferenceOf(o))
}
