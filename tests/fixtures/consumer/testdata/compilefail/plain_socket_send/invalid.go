package compilefail

import (
	"anvil.test/consumer/devicesocket"
	"anvil.test/consumer/devicesocket/wire"
	"context"
)

func invalid(ctx context.Context, c devicesocket.Socket, in wire.WorkerFrame) {
	_ = c.Send(ctx, in)
}
