package nullable_eq_null

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

func F() {
	u := rows.As[struct{}](models.Users.Query(), "u")
	expr.NullableEq[rows.Alias[struct{}, models.User], model.ID[models.User]](expr.At(rows.Scope(u), models.Users.IntroducerID), value.Null[model.ID[models.User]]())
}
