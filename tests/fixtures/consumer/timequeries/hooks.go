package timequeries

import (
	"context"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/temporal"
	"time"

	"github.com/alexchangmy/anvil/database/lifecycle"
	"github.com/alexchangmy/anvil/value"
)

// State is per-operation test instrumentation; model changes contain stored
// snapshots while ORMCreatedAt and ORMUpdatedAt record inputs before conventions.
type State struct {
	ORMCreatedAt value.Optional[time.Time]
	ORMUpdatedAt value.Optional[temporal.DateTime]
	ORMChanges   []orm.Changes[Member]
	Committed    []lifecycle.Operation
	VetoAfter    bool
}

type stateKey struct{}

func WithState(ctx context.Context, state *State) context.Context {
	return context.WithValue(ctx, stateKey{}, state)
}
