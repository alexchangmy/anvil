package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.ForceDeleteUsing(models.Users.Query(), rows.From(models.Users.Query()))
