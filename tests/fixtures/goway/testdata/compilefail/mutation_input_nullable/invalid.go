package invalid

import (
	"anvil.test/goway/coremodels"
	h "anvil.test/goway/models/hooks"
	m "anvil.test/goway/models/mutators"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/foundation"
	"github.com/alexchangmy/anvil/value"
)

var _ = context.Background
var _ *database.DB
var _ foundation.Resolver
var _ value.Optional[h.Member]
var _ m.Member
var _ orm.Hooks[h.Member]

var _ value.Optional[value.Nullable[coremodels.StoredLabel]] = orm.WriteNullableGet(new(orm.Write[m.Member]), func() func(arg0 coremodels.LabelInput) orm.Assignment[m.Member] {
	receiver := m.Members.Note
	return func(arg0 coremodels.LabelInput) orm.Assignment[m.Member] {
		return orm.Set(receiver, arg0)
	}
}())
