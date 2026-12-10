package invalid

import "github.com/alexchangmy/anvil/database/orm"

type first struct{}
type second struct{}

var _ = orm.Predicate[second](orm.Predicate[first]{})
