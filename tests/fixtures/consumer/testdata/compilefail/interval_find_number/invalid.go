package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/consumer/intervalqueries"
	"context"
)

func invalid() { _, _ = orm.Find(context.Background(), nil, intervalqueries.Labels.Table, 1) }
