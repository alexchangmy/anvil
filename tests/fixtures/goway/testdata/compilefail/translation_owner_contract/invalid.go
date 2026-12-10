package invalid

import (
	a "anvil.test/goway/models/extensions"
	"context"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/translations"
)

func invalid(manager *translations.Manager) {
	field := translations.Define(a.Owner, "title", translations.Options{})
	_ = field.Set(context.Background(), manager, orm.IdentityOf(a.Authors.Table, a.Authors.Key()).Reference(1), "en", "text")
}
