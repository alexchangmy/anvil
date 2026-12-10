package invalid

import (
	"context"
	"github.com/alexchangmy/anvil/auth/lockout"
)

func bad(ctx context.Context, th lockout.Throttle[string]) {
	th.Run(ctx, "member", func(context.Context) (string, error) { return "yes", nil })
}
