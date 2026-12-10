package role_soft_write

import (
	m "anvil.test/goway/testdata/footprint/role_soft_read"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

func Write(ctx context.Context, db database.Transactor, id int64) (m.Model, error) {
	return orm.ForceDelete(ctx, db, m.Models.Query().WithTrashed(), m.Models.Soft, m.Models.Key(), id)
}
