package projection_type

import (
	"anvil.test/goway/models"
	"anvil.test/goway/reporting"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

func F() {
	u := rows.As[struct{}](models.Users.Query(), "u")
	rows.Map(reporting.OrderRows.Amount, expr.At(rows.Scope(u), models.Users.Email))
}
