package invalid

import (
	orm "github.com/alexchangmy/anvil/database/orm"
	temporal "github.com/alexchangmy/anvil/temporal"
	time "time"
)

type M struct{}

var field orm.UpdatedAt[M, temporal.DateTime]
var _ = orm.Set(field, time.Time{})
