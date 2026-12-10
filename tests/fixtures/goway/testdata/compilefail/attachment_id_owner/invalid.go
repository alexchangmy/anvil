package invalid

import (
	a "anvil.test/goway/models/extensions"
	"context"
	"github.com/alexchangmy/anvil/attachments"
	"github.com/alexchangmy/anvil/extensions"
)

func invalid(manager *attachments.Manager, id attachments.ID[a.Author]) {
	collection := attachments.Define(a.Owner, "files", attachments.Policy{})
	_, _ = collection.Find(context.Background(), manager, extensions.ORMIdentity(a.Owner).Reference(1), id)
}
