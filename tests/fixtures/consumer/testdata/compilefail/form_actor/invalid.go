package invalid

import (
	"context"

	"anvil.test/consumer/requestflow"
	http "github.com/alexchangmy/anvil/http"
)

var _ = http.AuthorizeActor[http.NoPath, requestflow.Search, requestflow.Submission, requestflow.Account, requestflow.Reply](requestflow.AccountEndpoint(http.GuardBinding[requestflow.Account]{}), func(context.Context, string, requestflow.Request) error { return nil })
