package invalid

import "github.com/alexchangmy/anvil/database/orm"

type scope struct{}

func escape(source orm.InsertMapping[scope, scope]) {
	_ = orm.UpdateMapping[scope, scope](source)
}
