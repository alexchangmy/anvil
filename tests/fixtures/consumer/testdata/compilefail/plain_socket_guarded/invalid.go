package compilefail

import (
	"context"

	"anvil.test/consumer/devicesocket"
	"anvil.test/consumer/devicesocket/wire"
	h "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/websocket/plain"
)

type Worker struct{}

func invalid(route h.Route[h.NoPath], binding h.GuardBinding[Worker], rule h.AccessRule[Worker], handler func(context.Context, h.NoQuery, devicesocket.Socket) error) {
	_ = h.HandlePlainWebSocket[h.NoQuery, h.NoQuery, wire.WorkerFrame, wire.CoordinatorFrame](h.RouteAuthenticated(route, binding, rule), h.PlainAdmission[h.NoQuery, h.NoQuery]{}, plain.DefaultLimits(), wire.WorkerFrameJSON(), wire.CoordinatorFrameJSON(), wire.CoordinatorFrame{}, handler)
}
