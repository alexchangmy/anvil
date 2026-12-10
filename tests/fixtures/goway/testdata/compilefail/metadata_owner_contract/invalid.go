package invalid

import (
	a "anvil.test/goway/models/extensions"
	"context"
	"github.com/alexchangmy/anvil/contract"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/metadata"
)

func invalid(manager *metadata.Manager) {
	key := metadata.Define(a.Owner, "seo", 1, contract.StringJSON[string]())
	_, _ = key.Get(context.Background(), manager, orm.IdentityOf(a.Authors.Table, a.Authors.Key()).Reference(1))
}
