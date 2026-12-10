package idempotenthttp

import (
	"context"
	"fmt"
	"strconv"

	"github.com/alexchangmy/anvil/database"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/idempotency"
	"github.com/alexchangmy/anvil/webhook"
)

// doc-example:begin verified-webhook-route
type ProviderAccount int64

func WebhookRouter(verifier *webhook.Verifier[ProviderAccount], store *idempotency.Store, record func(context.Context, *database.Tx, Submission) error) (*anvilhttp.Router, error) {
	route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "provider.webhook", Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath("/webhook"))
	endpoint := anvilhttp.DefineEndpoint(route, anvilhttp.EmptyQuery(), SubmissionBody(), anvilhttp.EmptyResponse(204))
	endpoint = anvilhttp.ConfigureEndpoint(endpoint, anvilhttp.Use(anvilhttp.VerifyWebhook(verifier)))
	idempotent := anvilhttp.Idempotent(endpoint, store, idempotency.Definition{ID: "provider.delivery", Version: 1})

	type input = anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, Submission]
	registration := idempotent.Handle(func(ctx context.Context, _ input) (idempotency.Scope, error) {
		delivery, ok := verifier.FromContext(ctx)
		if !ok {
			return idempotency.Scope{}, fmt.Errorf("verified delivery missing")
		}
		return idempotency.NewScope(string(delivery.Provider()), strconv.FormatInt(int64(delivery.Account()), 10))
	}, func(ctx context.Context, tx *database.Tx, in input) (anvilhttp.NoContent, error) {
		return anvilhttp.NoContent{}, record(ctx, tx, in.Body)
	})
	return anvilhttp.NewRouter(registration)
}

// doc-example:end verified-webhook-route
