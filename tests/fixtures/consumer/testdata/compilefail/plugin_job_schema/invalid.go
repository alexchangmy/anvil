package compilefail

import (
	"anvil.test/pluginbase"
	"anvil.test/plugindep"
	"github.com/alexchangmy/anvil/jobs"
)

type Other struct{ Value string }

var _ = jobs.RegisterJob[Other](nil, pluginbase.Dispatcher, plugindep.Job, nil)
