package invalid

import (
	"anvil.test/consumer/softqueries"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/model"
)

func invalid(db *database.DB) {
	_, _ = orm.ForceDelete(context.Background(), db, softqueries.Members.Query().WithTrashed(), softqueries.Members.Soft, softqueries.Members.Key(), model.ID[softqueries.Membership]{})
}
