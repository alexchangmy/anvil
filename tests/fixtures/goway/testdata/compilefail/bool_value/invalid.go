package bool_value

import (
	"github.com/alexchangmy/anvil/database/orm"
)

type A struct{ Flag string }

func bad(b orm.Builder[A], a *A) { _ = orm.BoolOf(b, &a.Flag) }
