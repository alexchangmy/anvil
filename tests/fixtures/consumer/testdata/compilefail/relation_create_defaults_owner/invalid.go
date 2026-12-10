package invalid

import (
	"context"

	"anvil.test/consumer/linkqueries"

	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

func invalid(ctx context.Context, db *database.DB) {
	defaults := []orm.Assignment[linkqueries.Member]{orm.Set(linkqueries.Members.Name, "wrong")}
	_, _ = orm.AttachMany(ctx, db, linkqueries.MemberLinks.Groups, linkqueries.Member{}, []linkqueries.Group{}, defaults...)
}
