package database

import (
	"errors"
	"testing"

	"github.com/alexchangmy/anvil/fault"
	"github.com/alexchangmy/anvil/internal/sqlowner"
)

func TestOwnerBridgesRejectZeroCapabilityBeforeEffects(t *testing.T) {
	var zero sqlowner.AutocommitSeal
	var outcome sqlowner.OutcomeSeal
	var observer sqlowner.ObserverSeal
	// Nil receivers prove rejection happens before acquiring or marking a pool.
	var db *DB
	rows, err := db.AnvilAutocommitQuery(zero, t.Context(), "SELECT 1")
	if rows != nil || !errors.Is(err, fault.Invalid) {
		t.Fatal(rows, err)
	}
	rows, err = (PrimaryExecutor{}).AnvilAutocommitQuery(zero, t.Context(), "SELECT 1")
	if rows != nil || !errors.Is(err, fault.Invalid) {
		t.Fatal(rows, err)
	}
	if !errors.Is(AnvilStatementUnknown(outcome, "write", errors.New("private")), fault.Invalid) {
		t.Fatal("zero seal classified a statement")
	}
	for _, known := range []bool{func() bool { _, ok := db.AnvilObservers(observer); return ok }(), func() bool { _, ok := (*Session)(nil).AnvilObservers(observer); return ok }(), func() bool { _, ok := (*Tx)(nil).AnvilObservers(observer); return ok }()} {
		if known {
			t.Fatal("zero seal published observer ownership")
		}
	}
}
