package extensionstore

import (
	"context"

	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/fault"
	"github.com/alexchangmy/anvil/internal/safeerror"
)

// RequireReadCommitted checks that later statements can see commits made while
// the transaction waited for an owner lock. PostgreSQL treats READ UNCOMMITTED
// as READ COMMITTED.
func RequireReadCommitted(ctx context.Context, tx *database.Tx, message string) error {
	var isolation string
	if err := database.ScanOne(ctx, tx, "SHOW transaction_isolation", nil, &isolation); err != nil {
		return err
	}
	if isolation != "read committed" && isolation != "read uncommitted" {
		return safeerror.NewFault(fault.Invalid, message)
	}
	return nil
}
