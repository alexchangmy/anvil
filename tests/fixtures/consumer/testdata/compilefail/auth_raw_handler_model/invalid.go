package invalid

import (
	"net/http"

	"anvil.test/consumer/models"
	h "github.com/alexchangmy/anvil/http"
)

var route h.AuthenticatedRoute[h.NoPath, models.User]
var _ = h.HandleAuthenticatedRaw[h.NoPath, models.User](route, func(http.ResponseWriter, *http.Request, models.Order, h.NoPath) {})
