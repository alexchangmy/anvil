package invalid

import (
	"anvil.test/goway/models"
	h "anvil.test/goway/models/hooks"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

var db *database.DB
var _, _ = orm.UpdateOrCreate(context.Background(), db, h.Members.Query(), []orm.Assignment[h.Member]{}, func(context.Context, *database.Tx, models.Order) ([]orm.Assignment[h.Member], error) { return nil, nil })
