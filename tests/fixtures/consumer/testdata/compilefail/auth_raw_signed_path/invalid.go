package invalid

import (
	"context"
	"time"

	"anvil.test/consumer/authenticating"
	"anvil.test/consumer/models"
	h "github.com/alexchangmy/anvil/http"
)

var route h.SignedAuthenticatedRoute[authenticating.OrderPath, models.User]

func invalid() {
	_, _ = h.SignedAuthenticatedRouteURL[authenticating.OrderPath, models.User](route, context.Background(), h.Origin("https://example.test"), h.NoPath{}, time.Now())
}
