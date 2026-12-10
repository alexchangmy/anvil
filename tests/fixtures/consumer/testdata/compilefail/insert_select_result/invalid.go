package invalid

import (
	"anvil.test/consumer/linkqueries"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

func invalid(ctx context.Context, db database.Transactor) {
	var result []linkqueries.Member
	result, _ = rows.InsertFrom(rows.From(linkqueries.Members.Query()), linkqueries.Archives.Query()).Returning(ctx, db, 1)
	_ = result
}
