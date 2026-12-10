package postgres

import (
	"context"

	"github.com/alexchangmy/anvil/auth/mfa"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/fault"
	"github.com/alexchangmy/anvil/internal/mfastore"
	"github.com/alexchangmy/anvil/internal/safeerror"
	"github.com/alexchangmy/anvil/internal/sqloutcome"
)

// Prune removes at most limit expired pending factors, skipping locked rows and
// acquiring no model locks. With an error, it returns the count only when the
// error confirms the commit.
func (b *Backend) Prune(ctx context.Context, address mfa.Address, limit int) (uint64, error) {
	scope, err := address.Key()
	if err != nil {
		return 0, err
	}
	if limit < 1 || limit > mfa.MaxPrune {
		return 0, safeerror.NewFault(fault.Invalid, "invalid MFA prune limit")
	}
	var removed uint64
	err = b.within(ctx, func(tx *database.Tx) error {
		removed = 0
		now, err := b.now()
		if err != nil {
			return err
		}
		fields := mfastore.Factors
		rows, err := orm.AllLocked(ctx, tx, orm.Lock(factors(scope).Where(orm.Lte(fields.PendingUntil, now)).OrderBy(orm.Asc(fields.Key())).Limit(limit)).SkipLocked())
		if err != nil {
			return err
		}
		// Pruning never locks a model or credential row, avoiding inverse lock order.
		for _, row := range rows {
			record, err := decode(address, row)
			if err != nil {
				return err
			}
			expiry, pending := record.PendingUntil.Get()
			if !pending || expiry.UTC().After(now.UTC()) {
				continue
			}
			if _, err := orm.Delete(ctx, tx, factors(scope), mfastore.Factors.Key(), row.Key); err != nil {
				return err
			}
			removed++
		}
		return nil
	})
	if !sqloutcome.ConfirmedOuterCommit(err) {
		return 0, err
	}
	return removed, err
}
