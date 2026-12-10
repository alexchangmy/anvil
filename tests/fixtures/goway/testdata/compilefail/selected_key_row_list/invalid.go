package selected_key_row_list

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.DistinctOn(rows.FromModel(models.Users.Query()), expr.Key(expr.AsSelected(expr.Row(expr.Value(models.Users.Age)))))
