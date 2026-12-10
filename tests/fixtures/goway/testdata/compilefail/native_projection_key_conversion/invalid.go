package invalid

import "github.com/alexchangmy/anvil/database/orm/expr"

type scope struct{}

func escape(source expr.ProjectionKey[scope]) {
	_ = expr.GroupKey[scope](source)
}
