package invalid

import "github.com/alexchangmy/anvil/database/orm"

type record struct{ ID int64 }

func escape(source orm.Query[record]) {
	_ = orm.Query[record](orm.Lock(source))
}
