package terminal_create_or_first

import (
	m "anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

func Run(ctx context.Context, db database.Transactor) (m.WriteRecord, error) {
	return orm.CreateOrFirst(ctx, db, m.WriteRecords.Query().Where(orm.Eq(m.WriteRecords.Name, "one")))
}
