package invalid

import (
	"github.com/alexchangmy/anvil/logging"
	"github.com/alexchangmy/anvil/pubsub"
)

func invalid(channels *logging.Channels, name pubsub.ConnectionName) { _, _ = channels.Channel(name) }
