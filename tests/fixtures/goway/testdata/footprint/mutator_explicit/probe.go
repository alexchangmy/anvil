package mutator_explicit

import (
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/value"
	"strings"
)

type Model struct {
	ID    int64
	Name  string
	Maybe value.Nullable[string]
}
type Fields struct {
	orm.Table[Model, int64]
	Name  orm.InputText[Model, string, string]
	Maybe orm.NullableInputText[Model, string, string]
}

func normalize(v string) (string, error) { return strings.TrimSpace(v), nil }

var Models = orm.Define("explicit", func(b orm.Builder[Model], m *Model) Fields {
	return Fields{orm.TableOf(b, &m.ID), orm.InputTextOf(b, &m.Name, normalize), orm.NullableInputTextOf(b, &m.Maybe, normalize)}
})
