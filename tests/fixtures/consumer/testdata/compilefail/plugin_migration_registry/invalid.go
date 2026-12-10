package compilefail

import (
	"github.com/alexchangmy/anvil/foundation"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/plugin"
)

var _ = plugin.RegisterMigrations(nil, foundation.NewKey[*anvilhttp.Router]("wrong"))
