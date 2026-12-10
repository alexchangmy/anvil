package invalid

import (
	"anvil.test/consumer/outgoing"
	"context"
	"github.com/alexchangmy/anvil/httpclient"
)

func invalid(r httpclient.Response) {
	_, _ = httpclient.DecodeJSON[outgoing.CreateAccount](context.Background(), r, outgoing.AccountReceiptJSON())
}
