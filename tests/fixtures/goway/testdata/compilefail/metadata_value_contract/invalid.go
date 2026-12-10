package invalid

import (
	a "anvil.test/goway/models/extensions"
	"context"
	"github.com/alexchangmy/anvil/contract"
	"github.com/alexchangmy/anvil/extensions"
	"github.com/alexchangmy/anvil/metadata"
)

func invalid(manager *metadata.Manager) {
	key := metadata.Define(a.Owner, "seo", 1, contract.StringJSON[string]())
	_ = key.Set(context.Background(), manager, extensions.ORMIdentity(a.Owner).Reference(1), 42)
}
