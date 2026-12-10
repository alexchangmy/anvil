package compilefail

import "github.com/alexchangmy/anvil/observability"

var dynamic string
var _ = observability.Operation{Kind: observability.Job, Name: dynamic}
