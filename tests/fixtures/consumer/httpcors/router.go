// Package httpcors applies typed browser sharing to a generated endpoint router.
package httpcors

import (
	"net/http"
	"time"

	"anvil.test/consumer/httpendpoints"
	"anvil.test/consumer/httpmiddleware"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

const BrowserOrigin anvilhttp.Origin = "https://console.example.test"

func Handler(service httpendpoints.Service) (http.Handler, error) {
	router, err := httpmiddleware.Router(httpendpoints.Update, service.Update)
	if err != nil {
		return nil, err
	}
	return anvilhttp.ApplyMiddleware(router, anvilhttp.CORS(anvilhttp.CORSConfig{
		Origins:       []anvilhttp.Origin{BrowserOrigin},
		Methods:       []anvilhttp.Method{anvilhttp.PATCH},
		Headers:       []anvilhttp.HeaderName{"Content-Type", "Authorization"},
		ExposeHeaders: []anvilhttp.HeaderName{"X-Matched-Route"},
		Credentials:   true,
		MaxAge:        10 * time.Minute,
	}))
}
