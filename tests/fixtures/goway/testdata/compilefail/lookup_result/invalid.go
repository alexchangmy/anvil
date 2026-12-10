package invalid

import (
	"anvil.test/goway/models"
	h "anvil.test/goway/models/hooks"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

var db *database.DB
var row models.Order

func invalid() { row, _ = orm.FirstOrCreate(context.Background(), db, h.Members.Query()) }
