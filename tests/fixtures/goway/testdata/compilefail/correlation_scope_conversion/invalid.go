package correlation_scope_conversion

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.Inner[models.User, models.Order](rows.Correlation[models.User, models.Order]{})
