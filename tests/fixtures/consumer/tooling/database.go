package tooling

import (
	"context"
	"fmt"

	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/testkit/factory"
)

func Records() (*factory.Factory[models.WriteRecord, []orm.Assignment[models.WriteRecord]], error) {
	return factory.Define(models.WriteRecords.Table, func(_ context.Context, n factory.Sequence) ([]orm.Assignment[models.WriteRecord], error) {
		return []orm.Assignment[models.WriteRecord]{orm.Set(models.WriteRecords.Name, fmt.Sprintf("record-%d", n))}, nil
	})
}
func UserPlan(ctx context.Context, executor database.Executor) (orm.Plan, error) {
	return orm.Explain(ctx, executor, models.Users.Query().Limit(10))
}
func LockedUserPlan(ctx context.Context, tx *database.Tx) (orm.Plan, error) {
	return orm.ExplainAnalyzeLocked(ctx, tx, orm.Lock(models.Users.Query()))
}
