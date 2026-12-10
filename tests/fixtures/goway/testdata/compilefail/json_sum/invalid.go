package json_sum

import (
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
)

type doc struct{}

var _ = expr.Sum(orm.JSON[doc, string]{})
