package invalid

import (
	h "anvil.test/goway/models/hooks"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

var db *database.DB
var _, _ = orm.ExplainLocked(context.Background(), db, orm.Lock(h.Members.Query()))
