package aggregate_input_json

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

type input struct{ Text string }

var _ = expr.Sum(orm.InputJSON[models.User, input, string]{})
