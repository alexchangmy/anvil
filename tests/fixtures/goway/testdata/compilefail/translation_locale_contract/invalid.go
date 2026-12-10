package invalid

import (
	a "anvil.test/goway/models/extensions"
	"context"
	"github.com/alexchangmy/anvil/extensions"
	"github.com/alexchangmy/anvil/translations"
)

func invalid(manager *translations.Manager, raw string) {
	field := translations.Define(a.Owner, "title", translations.Options{})
	_ = field.Set(context.Background(), manager, extensions.ORMIdentity(a.Owner).Reference(1), raw, "text")
}
