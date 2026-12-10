package invalid

import "github.com/alexchangmy/anvil/database/orm"

type scope struct{}

func escape(source orm.NullableColumn[scope, int64]) {
	_ = orm.Number[scope, int64](source)
}
