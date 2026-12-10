package invalid

import (
	"net/http"

	"anvil.test/consumer/models"
	h "github.com/alexchangmy/anvil/http"
)

var route h.OptionalAuthenticationRoute[h.NoPath, models.User]
var _ = h.HandleOptionalRaw[h.NoPath, models.User](route, func(http.ResponseWriter, *http.Request, models.User, h.NoPath) {})
