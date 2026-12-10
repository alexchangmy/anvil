package invalid

import (
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var db *database.DB
var _ = expr.SetTrigramThreshold(context.Background(), db, 0.6)
