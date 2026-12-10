package invalid

import (
	fixture "anvil.test/consumer/idempotenthttp"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/idempotency"
)

func bad(store *idempotency.Store) {
	endpoint := fixture.Endpoint()
	http.Idempotent(endpoint, store, idempotency.Definition{ID: "test", Version: 1}).Handle(func(context.Context, fixture.Request) (idempotency.Scope, error) { return idempotency.Scope{}, nil }, func(context.Context, *database.DB, fixture.Request) (fixture.Receipt, error) {
		return fixture.Receipt{}, nil
	})
}

var _ http.NoBody
