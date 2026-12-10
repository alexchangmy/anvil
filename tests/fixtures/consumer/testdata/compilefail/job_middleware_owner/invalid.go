package invalid

import (
	"anvil.test/consumer/background"
	"github.com/alexchangmy/anvil/jobs"
)

var foreign jobs.Middleware[background.RemoveExport]
var _ = jobs.HandlerOptions[background.Welcome]{Middleware: []jobs.Middleware[background.Welcome]{foreign}}
