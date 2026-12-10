package invalid

import (
	"anvil.test/consumer/linkqueries"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

var db *database.DB
var _, _ = orm.UpdateOrCreate(context.Background(), db, linkqueries.Memberships.Query(), []orm.Assignment[linkqueries.Membership]{}, func(context.Context, *database.Tx, linkqueries.Member) ([]orm.Assignment[linkqueries.Membership], error) {
	return nil, nil
})
