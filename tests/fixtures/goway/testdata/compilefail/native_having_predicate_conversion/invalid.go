package invalid

import "github.com/alexchangmy/anvil/database/orm/expr"

type scope struct{}

func escape(source expr.HavingPredicate[scope]) {
	_ = expr.Predicate[scope](source)
}
