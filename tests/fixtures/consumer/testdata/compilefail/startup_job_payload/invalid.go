package invalid

import (
	"anvil.test/consumer/bootstrap"
	"context"
	"github.com/alexchangmy/anvil/jobs"
)

func invalid(bound jobs.Bound[bootstrap.Profile]) {
	_, _ = bound.Dispatch(context.Background(), bootstrap.Operator{}, jobs.Options[bootstrap.Profile]{})
}
