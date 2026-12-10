package aggregate_temporal_avg

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

var _ = expr.Avg(models.Users.Birthday)
