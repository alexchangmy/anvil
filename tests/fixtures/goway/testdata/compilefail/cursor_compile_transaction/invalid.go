package cursor_compile_transaction

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _, _ = rows.CompileCursor(rows.LockedRecord(orm.Lock(models.Users.Query())))
