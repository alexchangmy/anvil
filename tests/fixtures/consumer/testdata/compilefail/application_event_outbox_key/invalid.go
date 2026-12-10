package invalid

import (
	"github.com/alexchangmy/anvil/application"
	"github.com/alexchangmy/anvil/foundation"
	"github.com/alexchangmy/anvil/jobs"
)

var _ = application.EventOutbox(foundation.NewKey[*jobs.Outbox]("wrong"), "publications")
