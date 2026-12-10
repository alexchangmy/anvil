package compilefail

import (
	"anvil.test/consumer/binarymodels"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var _ = rows.Map(binarymodels.Views.Body, expr.Value(binarymodels.Records.Note))
