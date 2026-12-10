package invalid

import "github.com/alexchangmy/anvil/database/orm"

type first struct{}
type second struct{}

var _ = orm.Assignment[second](orm.Assignment[first]{})
