package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
	"github.com/alexchangmy/anvil/value"
)

var _ = expr.NullableNumericRange(expr.WindowFor(rows.ModelScope(models.Users.Query())), expr.Nullable(expr.AsSelected(expr.Row(expr.Value(models.Users.Age))))).Preceding(value.Of(1))
