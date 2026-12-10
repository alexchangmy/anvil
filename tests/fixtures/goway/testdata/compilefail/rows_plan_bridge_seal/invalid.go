package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/rows"
	"github.com/alexchangmy/anvil/internal/sqlowner"
)

var _ = rows.AnvilNewDynamicSlot[models.User, string](sqlowner.Queries())
