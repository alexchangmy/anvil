package arithmetic_owner

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var age = expr.Value(models.Users.Age)
var email = expr.Value(models.Users.Email)

type otherSide struct{}

var other = rows.As[otherSide](models.Users.Query(), "other")
var _ = expr.Add(age, expr.At(rows.Scope(other), models.Users.Age))
