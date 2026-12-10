// Package httpproxy resolves client attribution before invoking typed services.
package httpproxy

import (
	"net/http"
	"net/netip"

	"anvil.test/consumer/httpendpoints"
	"anvil.test/consumer/httpmiddleware"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

func Handler(service httpendpoints.Service) (http.Handler, error) {
	router, err := httpmiddleware.Router(httpendpoints.Update, service.Update)
	if err != nil {
		return nil, err
	}
	return anvilhttp.ApplyMiddleware(router, anvilhttp.TrustedProxy(anvilhttp.TrustedProxyConfig{
		// These are fixture peers only. A deployed app declares its actual proxies.
		Proxies: []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8"), netip.MustParsePrefix("::1/128")},
		Headers: []anvilhttp.ProxyHeader{anvilhttp.ForwardedHeader(), anvilhttp.XForwardedForHeader()},
	}))
}
