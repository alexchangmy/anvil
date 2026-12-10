package invalid

import (
	"context"

	"anvil.test/consumer/linkqueries"

	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

func invalid(db *database.DB) {
	_, _ = orm.Attach(context.Background(), db, linkqueries.MemberLinks.Groups, linkqueries.Member{}, linkqueries.Group{}, []orm.Assignment[linkqueries.Friendship]{}...)
}
