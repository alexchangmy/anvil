package invalid

import (
	"anvil.test/consumer/authenticating"
	"context"
	h "github.com/alexchangmy/anvil/http"
	"time"
)

var endpoint authenticating.SignedOrderEndpoint

func invalid() {
	_, _ = endpoint.URL(context.Background(), h.Origin("https://example.test"), authenticating.OrderPath{}, h.NoBody{}, time.Now())
}
