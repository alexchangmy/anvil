package orm

import (
	"context"
	"unsafe"

	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/lifecycle"
	"github.com/alexchangmy/anvil/internal/ormcore"
	"github.com/alexchangmy/anvil/internal/sqlowner"
)

// AnvilModelRead retains complete hydration, retrieval and eager-load ownership.
// Example: AnvilModelRead(Users.Query().With(UserRelations.Orders),sqlowner.Metadata()).
func AnvilModelRead[M any](q Query[M], seal sqlowner.MetadataSeal) ormcore.RecordSource {
	if !seal.Valid() {
		return ormcore.RecordSource{Source: ormcore.Source{Err: invalid("invalid SQL owner capability")}}
	}
	plain := q
	plain.state.relations = nil
	source := AnvilSource(plain, seal)
	if source.Err != nil {
		return ormcore.RecordSource{Source: source}
	}
	source.Checks = []func() error{sourceCheck(q.state)}
	record := modelRecord(q.state.table)
	if len(q.state.relations) != 0 {
		callbacks := record.Callbacks
		record.Callbacks = func(ex database.Executor, data func() (unsafe.Pointer, int), relationLimit int) *ormcore.ReadCallbacks {
			hooks := callbacks(ex, data, relationLimit)
			return &ormcore.ReadCallbacks{Needed: func(lifecycle.Observers) bool { return true }, Complete: func(ctx context.Context, set lifecycle.Observers) error {
				if err := hooks.Complete(ctx, set); err != nil {
					return err
				}
				base, count := data()
				if relationLimit > 0 {
					count = min(count, relationLimit)
				}
				return loadPlans(ctx, ex, base, count, q.state.relations)
			}}
		}
	}
	return ormcore.RecordSource{Source: source, Record: record}
}
