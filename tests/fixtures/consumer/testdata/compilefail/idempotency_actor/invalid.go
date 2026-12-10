package invalid

import (
	fixture "anvil.test/consumer/idempotenthttp"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/idempotency"
)

func bad(endpoint http.AuthenticatedIdempotentEndpoint[fixture.Path, http.NoQuery, fixture.Submission, fixture.Actor, fixture.Receipt]) {
	endpoint.Handle(func(context.Context, fixture.Actor, fixture.Request) (idempotency.Scope, error) {
		return idempotency.Scope{}, nil
	}, func(context.Context, *database.Tx, fixture.Workspace, fixture.Request) (fixture.Receipt, error) {
		return fixture.Receipt{}, nil
	})
}
