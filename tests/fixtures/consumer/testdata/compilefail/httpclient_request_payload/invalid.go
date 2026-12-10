package invalid

import (
	"anvil.test/consumer/outgoing"
	"context"
	"github.com/alexchangmy/anvil/httpclient"
)

func invalid(r httpclient.Request) {
	_, _ = httpclient.JSON(context.Background(), r, outgoing.CreateAccountJSON(), outgoing.AccountReceipt{})
}
