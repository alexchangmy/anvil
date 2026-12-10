package invalid

import "github.com/alexchangmy/anvil/database/orm/expr"

type record struct{}

var _ = expr.TrigramMatch[record, string]("name", "word")
