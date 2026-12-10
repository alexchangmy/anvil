package invalid

import "github.com/alexchangmy/anvil/database/orm"

type scope struct{}

func escape(source orm.UpdateSource[scope, scope]) {
	_ = orm.DeleteSource[scope, scope](source)
}
