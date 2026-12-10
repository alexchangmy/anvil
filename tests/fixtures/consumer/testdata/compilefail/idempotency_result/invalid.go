package invalid

import (
	"context"

	fixture "anvil.test/consumer/idempotenthttp"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/idempotency"
)

func bad(store *idempotency.Store) {
	endpoint := fixture.Endpoint()
	http.Idempotent(endpoint, store, idempotency.Definition{ID: "test", Version: 1}).Handle(func(context.Context, fixture.Request) (idempotency.Scope, error) { return idempotency.Scope{}, nil }, func(context.Context, *database.Tx, fixture.Request) (fixture.Submission, error) {
		return fixture.Submission{}, nil
	})
}
