package authenticating

import (
	"context"

	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth/session"
	"github.com/alexchangmy/anvil/auth/token"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/schedule"
)

func pruneSessionsHourly(calendar schedule.Calendar, web *session.Sessions[models.User, model.ID[models.User]]) (schedule.Declaration, error) {
	// doc-example:begin prune-sessions-hourly
	return calendar.Hourly("auth.sessions.prune", func(ctx context.Context, _ schedule.Invocation) error {
		_, err := web.PruneExpired(ctx, 1024, 16)
		return err
	})
	// doc-example:end prune-sessions-hourly
}

func pruneTokensHourly(calendar schedule.Calendar, api *UserTokens) (schedule.Declaration, error) {
	// doc-example:begin prune-tokens-hourly
	return calendar.Hourly("auth.tokens.prune", func(ctx context.Context, _ schedule.Invocation) error {
		_, err := api.PruneExpired(ctx, token.MaxPruneFamilies, 16)
		return err
	})
	// doc-example:end prune-tokens-hourly
}
