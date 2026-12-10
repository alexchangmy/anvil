package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

type wrapped struct {
	orm.Text[models.User, string]
}

var _ = rows.MapUpdate(wrapped{models.Users.Email}, expr.Value(models.Users.Email))
