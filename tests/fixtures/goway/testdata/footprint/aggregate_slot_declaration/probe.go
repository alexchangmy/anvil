package aggregate_slot_declaration

import (
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/relation"
)

type Model struct {
	ID    int64
	Count relation.Value[int64]
}
type Fields struct {
	orm.Table[Model, int64]
	Count orm.Value[Model, int64]
}

var Models = orm.Define("slot_models", func(b orm.Builder[Model], m *Model) Fields {
	return Fields{orm.TableOf(b, &m.ID), orm.ValueOf(b, &m.Count)}
})
