package invalid

import (
	"github.com/alexchangmy/anvil/database/orm"
)

type scope struct{}

func escape(source orm.BelongsTo[scope, scope]) {
	_ = orm.HasMany[scope, scope](source)
}
