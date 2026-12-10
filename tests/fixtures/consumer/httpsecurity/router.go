// Package httpsecurity applies typed response policy to existing endpoints.
package httpsecurity

import (
	"net/http"
	"time"

	"anvil.test/consumer/httpendpoints"
	"anvil.test/consumer/httpproxy"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/value"
)

func Handler(service httpendpoints.Service) (http.Handler, error) {
	router, err := httpproxy.Handler(service)
	if err != nil {
		return nil, err
	}
	config := anvilhttp.DefaultSecurityHeadersConfig()
	config.Frame = anvilhttp.FrameSameOrigin
	config.HSTS = value.Set(anvilhttp.HSTSPolicy{MaxAge: 24 * time.Hour})
	config.Extra = []anvilhttp.ResponseHeader{{Name: "X-Build", Value: "fixture"}}
	return anvilhttp.ApplyMiddleware(router, anvilhttp.SecurityHeaders(config))
}
