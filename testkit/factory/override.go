package factory

import (
	"context"
	"slices"

	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/internal/sqlowner"
)

// Override is an ORM factory state that replaces the draft's assignment of the
// same column and appends the others, so one test can change a value the factory
// already sets. Two overrides of one column in the same call are refused by the
// insert as a repeated assignment; a later Override state replaces an earlier one.
// Example: users.CreateWith(ctx, db, factory.Override(orm.Set(models.Users.Email, "ada@example.test"))).
func Override[M any](assignments ...orm.Assignment[M]) State[[]orm.Assignment[M]] {
	owned := slices.Clone(assignments)
	return func(_ context.Context, draft []orm.Assignment[M]) ([]orm.Assignment[M], error) {
		return orm.AnvilOverrideAssignments(draft, owned, sqlowner.Metadata()), nil
	}
}
