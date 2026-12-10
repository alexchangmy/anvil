package probe

import (
	"github.com/alexchangmy/anvil/database/encrypted"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/value"
)

type M struct {
	ID    int64
	Value value.Nullable[encrypted.Text]
}
type Fields struct {
	orm.Table[M, int64]
	Value orm.NullableEncrypted[M, encrypted.Text]
}

var Table = orm.Define("probe", func(b orm.Builder[M], m *M) Fields {
	return Fields{orm.TableOf(b, &m.ID), orm.NullableEncryptedTextOf(b, &m.Value)}
})
