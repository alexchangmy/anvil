package invalid

import (
	"anvil.test/consumer/linkqueries"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

var db *database.DB
var _, _ = orm.FirstOrCreate(context.Background(), db, linkqueries.Memberships.Query(), orm.Set(linkqueries.Members.Name, "wrong"))
