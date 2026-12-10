package compilefail

import (
	"anvil.test/plugindep"
	"github.com/alexchangmy/anvil/foundation"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/jobs"
)

var _ = anvilhttp.RegisterRoute(nil, foundation.NewKey[*jobs.Dispatcher]("wrong"), plugindep.Route, nil)
