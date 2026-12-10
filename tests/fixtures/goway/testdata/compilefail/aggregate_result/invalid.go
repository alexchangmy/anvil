package invalid

import (
	j "anvil.test/goway/models/aggregates"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/decimal"
)

var _ = orm.LoadFrom[j.Parent]
var _ = expr.Count[j.Parent]
var _ decimal.Decimal
var invalid = j.ParentAggregates.Count.Using(j.ParentAggregates.Total)
