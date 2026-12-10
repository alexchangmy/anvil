package mutator_value

import (
	"anvil.test/consumer/mutatorqueries"
	"github.com/alexchangmy/anvil/database/orm"
)

func invalid(b orm.Builder[mutatorqueries.Member], m *mutatorqueries.Member) {
	_ = orm.InputTextOf(b, &m.Email, func(v int) (int, error) { return v, nil })
}
