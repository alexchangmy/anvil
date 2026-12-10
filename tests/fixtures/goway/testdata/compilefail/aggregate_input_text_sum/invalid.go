package aggregate_input_text_sum

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

type input struct{ Text string }

var _ = expr.Sum(orm.InputText[models.User, input, string]{})
