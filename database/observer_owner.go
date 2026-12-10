package database

import (
	"github.com/alexchangmy/anvil/database/lifecycle"
	"github.com/alexchangmy/anvil/internal/sqlowner"
)

// AnvilObservers returns the frozen observer snapshot of a concrete framework
// owner. Unknown wrappers cannot prove observer absence. The capability is
// validated here and is never passed to an application-implementable interface.
// Example (framework only): AnvilObservers(db, sqlowner.Observers()).
func AnvilObservers(writer any, seal sqlowner.ObserverSeal) (lifecycle.Observers, bool) {
	if !seal.Valid() {
		return lifecycle.Observers{}, false
	}
	switch owner := writer.(type) {
	case *DB:
		return owner.AnvilObservers(seal)
	case PrimaryExecutor:
		return owner.AnvilObservers(seal)
	case *PrimaryExecutor:
		if owner != nil {
			return owner.AnvilObservers(seal)
		}
	case *Session:
		return owner.AnvilObservers(seal)
	case *Tx:
		return owner.AnvilObservers(seal)
	}
	return lifecycle.Observers{}, false
}
