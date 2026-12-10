package invalid

import "github.com/alexchangmy/anvil/database/orm"

type first struct{}
type second struct{}

var _ = orm.Write[second](orm.Write[first]{})
