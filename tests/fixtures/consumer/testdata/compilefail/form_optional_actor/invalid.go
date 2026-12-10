package invalid

import (
	"context"

	"anvil.test/consumer/requestflow"
	http "github.com/alexchangmy/anvil/http"
)

var _ = http.AuthorizeOptionalActor[http.NoPath, requestflow.Search, requestflow.Submission, requestflow.Account, requestflow.Reply](requestflow.GuestEndpoint(http.GuardBinding[requestflow.Account]{}), func(context.Context, requestflow.Account, requestflow.Request) error { return nil })
