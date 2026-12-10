package column_interval

import (
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/temporal"
)

type Model struct {
	ID    int64
	Value temporal.Interval
}
type Fields struct {
	orm.Table[Model, int64]
	Value orm.Interval[Model]
}

var Models = orm.Define("models", func(b orm.Builder[Model], m *Model) Fields {
	return Fields{orm.TableOf(b, &m.ID), orm.IntervalOf(b, &m.Value)}
})
