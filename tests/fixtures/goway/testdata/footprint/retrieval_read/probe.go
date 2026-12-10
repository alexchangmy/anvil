package retrieval_read

import (
	n "anvil.test/goway/models/reads"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

func Read(ctx context.Context, db *database.DB) ([]n.Member, error) {
	return orm.All(ctx, db, n.Members.Query())
}
func Observe(observer orm.RetrievalObserver[n.Member]) { _, _ = observer.Declare(n.LocalReads) }
