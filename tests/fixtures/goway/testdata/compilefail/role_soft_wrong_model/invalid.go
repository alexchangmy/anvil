package invalid

import (
	"anvil.test/goway/models"
	h "anvil.test/goway/models/hooks"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.ForceDeleteUsing(models.Users.Query(), h.Members.Soft, rows.From(models.Users.Query()))
