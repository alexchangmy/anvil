package invalid

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/mutatorqueries"
	"github.com/alexchangmy/anvil/keyspace"
	"github.com/alexchangmy/anvil/lease"
	"github.com/alexchangmy/anvil/model"
)

var wrong = lease.Define[model.ID[mutatorqueries.Member]]("members", keyspace.TextKeys[model.ID[models.User]]())
