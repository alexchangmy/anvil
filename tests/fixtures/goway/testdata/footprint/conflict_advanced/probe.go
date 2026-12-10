package conflictadvanced

import (
	m "anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
	r "github.com/alexchangmy/anvil/database/orm/rows"
	"github.com/alexchangmy/anvil/value"
)

type lookup struct{}

func Write(ctx context.Context, db database.Transactor) (value.Optional[m.WriteRecord], error) {
	f := m.WriteRecords
	records := r.ConflictRowsOf(f.Query())
	stored, proposed := expr.At(records.Stored(), f.Amount), expr.At(records.Proposed(), f.Amount)
	policy := r.OnConflictKeys(expr.Group(expr.Add(expr.Value(f.Amount), expr.Value(f.Amount)))).DoUpdate(r.SetConflictValue(f.Amount, expr.Add(stored, proposed)))
	policy = r.ConflictTargetWhere(policy, expr.Eq(expr.Value(f.Enabled), true))
	alias := r.As[lookup](f.Query(), "lookup")
	c := r.Correlate(records, alias)
	inner := expr.At(r.InnerScope(c, r.Scope(alias)), f.Note)
	scalar := r.SelectCorrelatedScalar(c, expr.AsSelected(expr.Row(inner))).Limit(1)
	policy = policy.DoUpdate(r.SetConflictValue(f.Note, r.CorrelatedScalarNullableRowQuery(scalar)))
	policy = r.ConflictWhereRows(policy, expr.Greater(proposed, stored), scalar.Exists())
	return orm.Upsert(ctx, db, f.Query(), policy, orm.Set(f.Name, "input"))
}
