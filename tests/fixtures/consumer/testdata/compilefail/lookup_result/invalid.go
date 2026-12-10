package invalid

import (
	"anvil.test/consumer/linkqueries"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

var db *database.DB
var row linkqueries.Member

func invalid() { row, _ = orm.FirstOrCreate(context.Background(), db, linkqueries.Memberships.Query()) }
