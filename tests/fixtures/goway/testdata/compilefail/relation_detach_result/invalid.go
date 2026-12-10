package invalid

import (
	j "anvil.test/goway/models/joined"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

func invalid(ctx context.Context, db *database.DB) {
	rows, _ := orm.Detach(ctx, db, j.Peers, j.Parent{}, j.Target{})
	var wrong []j.Target = rows
	_ = wrong
}
