package cursor_compile_promoted

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

type wrapper struct{ rows.CursorQuery[models.User] }

var _, _ = rows.CompileCursor(wrapper{})
