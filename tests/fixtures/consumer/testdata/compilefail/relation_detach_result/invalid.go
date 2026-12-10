package invalid

import (
	"context"

	"anvil.test/consumer/linkqueries"

	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

func invalid(db *database.DB) {
	rows, _ := orm.Detach(context.Background(), db, linkqueries.MemberLinks.Groups, linkqueries.Member{}, linkqueries.Group{})
	var wrong []linkqueries.Friendship = rows
	_ = wrong
}
