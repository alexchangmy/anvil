package invalid

import (
	"github.com/alexchangmy/anvil/database/orm"
)

type scope struct{}

func escape(source orm.HasOne[scope, scope]) {
	_ = orm.HasMany[scope, scope](source)
}
