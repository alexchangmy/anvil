package invalid

import (
	"anvil.test/goway/models/scalars"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

type other struct{}

var alias = rows.As[other](scalars.Records.Query(), "other")
var _ = expr.Where(scalars.Records.Query(), expr.TrigramMatch(expr.At(rows.Scope(alias), scalars.Records.Name), "word"))
