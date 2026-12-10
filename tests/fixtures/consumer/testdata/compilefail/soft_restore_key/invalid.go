package invalid

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"anvil.test/consumer/softqueries"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/model"
)

func invalid(db *database.DB) {
	_, _ = orm.Restore(context.Background(), db, softqueries.Members.Table, model.ID[softqueries.Membership]{})
}
