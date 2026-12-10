package compilefail

import (
	"anvil.test/consumer/outgoing"
	"context"
	"github.com/alexchangmy/anvil/httpclient"
	"github.com/alexchangmy/anvil/testkit/http"
)

func invalid(ctx context.Context, response httpclient.Response) {
	var receipt outgoing.CreateAccount
	receipt, _ = http.DecodeJSON(ctx, response, outgoing.AccountReceiptJSON())
	_ = receipt
}
