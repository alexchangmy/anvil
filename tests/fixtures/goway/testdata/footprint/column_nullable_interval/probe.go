package column_nullable_interval

import (
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/temporal"
	"github.com/alexchangmy/anvil/value"
)

type Model struct {
	ID    int64
	Value value.Nullable[temporal.Interval]
}
type Fields struct {
	orm.Table[Model, int64]
	Value orm.NullableInterval[Model]
}

var Models = orm.Define("models", func(b orm.Builder[Model], m *Model) Fields {
	return Fields{orm.TableOf(b, &m.ID), orm.NullableIntervalOf(b, &m.Value)}
})
