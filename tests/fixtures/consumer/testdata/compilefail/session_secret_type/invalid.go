package invalid

import (
	"anvil.test/consumer/authenticating"
	"context"
	"github.com/alexchangmy/anvil/auth/session"
)

func bad(ctx context.Context, sessions *authenticating.UserSessions, hash session.Digest) {
	_, _ = sessions.Rotate(ctx, hash)
}
