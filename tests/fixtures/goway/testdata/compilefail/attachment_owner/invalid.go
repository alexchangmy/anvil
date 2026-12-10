package invalid

import (
	a "anvil.test/goway/models/extensions"
	"context"
	"github.com/alexchangmy/anvil/attachments"
	"github.com/alexchangmy/anvil/database/orm"
)

func invalid(manager *attachments.Manager) {
	collection := attachments.Define(a.Owner, "files", attachments.Policy{})
	_, _ = collection.Replace(context.Background(), manager, orm.IdentityOf(a.Authors.Table, a.Authors.Key()).Reference(1), attachments.Upload{})
}
