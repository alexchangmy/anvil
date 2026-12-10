package column_nullable_json

import (
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/value"
)

type Model struct {
	ID    int64
	Value value.Nullable[value.JSON[string]]
}
type Fields struct {
	orm.Table[Model, int64]
	Value orm.NullableJSON[Model, string]
}

var Models = orm.Define("models", func(b orm.Builder[Model], m *Model) Fields {
	return Fields{orm.TableOf(b, &m.ID), orm.NullableJSONOf(b, &m.Value)}
})
