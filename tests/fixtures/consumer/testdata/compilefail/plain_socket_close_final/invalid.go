package compilefail

import (
	"anvil.test/consumer/devicesocket"
	"anvil.test/consumer/devicesocket/wire"
	"github.com/alexchangmy/anvil/websocket/plain"
)

func invalid(c devicesocket.Socket, in wire.WorkerFrame) {
	_ = c.CloseWith(in, plain.PolicyViolation)
}
