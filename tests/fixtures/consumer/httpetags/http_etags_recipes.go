package httpetags

import (
	"net/http"
	"time"

	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/value"
)

func conditionalHandler(router http.Handler) (http.Handler, error) {
	// doc-example:begin http-etags-1
	config := anvilhttp.DefaultETagConfig()
	return anvilhttp.ApplyMiddleware(router, anvilhttp.ETags(config))
	// doc-example:end http-etags-1
}

func cachedHandler(router http.Handler) (http.Handler, error) {
	// doc-example:begin http-etags-2
	policy := anvilhttp.CachePolicy{
		Visibility:           anvilhttp.CachePublic,
		MaxAge:               time.Minute,
		SharedMaxAge:         value.Set(5 * time.Minute), // s-maxage
		StaleWhileRevalidate: 30 * time.Second,
	}
	return anvilhttp.ApplyMiddleware(router,
		anvilhttp.CacheControl(policy),
		anvilhttp.ETags(anvilhttp.DefaultETagConfig()),
	)
	// doc-example:end http-etags-2
}
