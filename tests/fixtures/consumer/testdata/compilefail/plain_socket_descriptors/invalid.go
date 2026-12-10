package compilefail

import (
	"context"

	"anvil.test/consumer/devicesocket"
	"anvil.test/consumer/devicesocket/wire"
	h "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/websocket/plain"
)

func invalid(route h.Route[h.NoPath], handler func(context.Context, h.NoQuery, devicesocket.Socket) error) {
	_ = h.HandlePlainWebSocket[h.NoQuery, h.NoQuery, wire.WorkerFrame, wire.CoordinatorFrame](route, h.PlainAdmission[h.NoQuery, h.NoQuery]{}, plain.DefaultLimits(), wire.CoordinatorFrameJSON(), wire.WorkerFrameJSON(), wire.CoordinatorFrame{}, handler)
}
