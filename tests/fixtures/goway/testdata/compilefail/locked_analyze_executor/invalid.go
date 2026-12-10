package invalid

import (
	h "anvil.test/goway/models/hooks"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

var db *database.DB
var ex database.Executor
var _, _ = orm.ExplainAnalyzeLocked(context.Background(), ex, orm.Lock(h.Members.Query()))
