package invalid

import (
	"github.com/alexchangmy/anvil/database/orm"
)

type scope struct{}

func escape(source orm.AggregateRelation[scope, scope]) {
	_ = orm.HasOne[scope, scope](source)
}
