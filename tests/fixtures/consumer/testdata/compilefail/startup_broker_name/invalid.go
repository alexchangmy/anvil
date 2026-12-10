package invalid

import (
	"github.com/alexchangmy/anvil/pubsub"
	"github.com/alexchangmy/anvil/websocket"
)

func invalid(brokers *pubsub.Brokers, name websocket.ConnectionName) { _, _ = brokers.Broker(name) }
