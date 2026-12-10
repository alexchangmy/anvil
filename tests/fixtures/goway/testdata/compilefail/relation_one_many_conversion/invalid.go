package invalid

import (
	"github.com/alexchangmy/anvil/database/orm"
)

type scope struct{}

func escape(source orm.One[scope, scope]) {
	_ = orm.Many[scope, scope](source)
}
