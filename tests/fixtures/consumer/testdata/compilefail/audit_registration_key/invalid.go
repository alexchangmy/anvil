package invalid

import (
	"github.com/alexchangmy/anvil/audit"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/events"
	"github.com/alexchangmy/anvil/foundation"
)

func invalid(r *foundation.Registrar, pool foundation.Key[*database.DB], wrong foundation.Key[*events.Bus]) {
	_ = audit.Register(r, pool, wrong, audit.DefaultConfig())
}
