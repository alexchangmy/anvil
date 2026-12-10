package invalid

import (
	"github.com/alexchangmy/anvil/events"
	"github.com/alexchangmy/anvil/foundation"
)

func invalid(r *foundation.Registrar, bus foundation.Key[*events.Bus]) {
	_ = events.RegisterOutbox(r, foundation.NewKey[*events.Bus]("wrong"), bus, "destination")
}
