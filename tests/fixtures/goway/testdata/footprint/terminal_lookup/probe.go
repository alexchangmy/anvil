package terminal_lookup

import (
	m "anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
)

func Run(ctx context.Context, db database.Transactor) (m.WriteRecord, error) {
	_, err := orm.CreateEach(ctx, db, m.WriteRecords.Query(), [][]orm.Assignment[m.WriteRecord]{{orm.Set(m.WriteRecords.Name, "one")}})
	if err != nil {
		return m.WriteRecord{}, err
	}
	_, err = orm.FirstOrCreate(ctx, db, m.WriteRecords.Query().Where(orm.Eq(m.WriteRecords.Name, "one")))
	if err != nil {
		return m.WriteRecord{}, err
	}
	return orm.UpdateOrCreate(ctx, db, m.WriteRecords.Query(), nil, func(context.Context, *database.Tx, m.WriteRecord) ([]orm.Assignment[m.WriteRecord], error) {
		return []orm.Assignment[m.WriteRecord]{orm.Set(m.WriteRecords.Name, "two")}, nil
	})
}
