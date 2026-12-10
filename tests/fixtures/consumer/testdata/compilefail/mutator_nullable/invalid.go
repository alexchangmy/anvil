package mutator_nullable

import (
	"anvil.test/consumer/mutatorqueries"
	"github.com/alexchangmy/anvil/database/orm"
)

func invalid(b orm.Builder[mutatorqueries.Member], m *mutatorqueries.Member) {
	_ = orm.InputTextOf(b, &m.Nickname, func(v string) (string, error) { return v, nil })
}
