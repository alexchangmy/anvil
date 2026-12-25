package upsertqueries

import (
	"context"
	"maps"
	"slices"

	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/decimal"
)

// doc-example:begin upsert-assigned
func SaveAmounts(ctx context.Context, db database.Transactor, amounts map[string]decimal.Decimal) ([]models.WriteRecord, error) {
	f := models.WriteRecords
	rows := make([][]orm.Assignment[models.WriteRecord], 0, len(amounts))
	for _, name := range slices.Sorted(maps.Keys(amounts)) {
		rows = append(rows, []orm.Assignment[models.WriteRecord]{
			orm.Set(f.Name, name), orm.Set(f.Amount, amounts[name]), orm.Set(f.Enabled, true)})
	}
	policy := orm.OnConflict(orm.ConflictKey(f.Name)).DoUpdateAssigned()
	return orm.UpsertMany(ctx, db, f.Query(), policy, rows)
}

// doc-example:end upsert-assigned
