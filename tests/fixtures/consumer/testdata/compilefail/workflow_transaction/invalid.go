package invalid

import (
	fixture "anvil.test/consumer/teamworkflow"
	"context"
	"github.com/alexchangmy/anvil/database"
)

func bad(service *fixture.Service, ctx context.Context, db *database.DB) {
	service.Submit(ctx, db, fixture.Actor{}, fixture.SubmissionRequest{})
}
