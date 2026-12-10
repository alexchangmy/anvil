package invalid

import (
	"anvil.test/consumer/eventqueries"
	"anvil.test/consumer/observerqueries"
	"github.com/alexchangmy/anvil/model"
)

var wrong = eventqueries.RecordCreated{ID: model.ID[observerqueries.Record]{}}
