package invalid

import "github.com/alexchangmy/anvil/database/orm"

type scope struct{}

func escape(source orm.NullableJSON[scope, int64]) {
	_ = orm.NullableNumber[scope, int64](source)
}
