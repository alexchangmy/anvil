package mutator_nullable

import (
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/value"
)

type Model struct {
	ID   int64
	Name value.Nullable[string]
}

func invalid(b orm.Builder[Model], m *Model) {
	_ = orm.InputTextOf(b, &m.Name, func(v string) (string, error) { return v, nil })
}
