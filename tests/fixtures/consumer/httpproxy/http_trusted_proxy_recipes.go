package httpproxy

import (
	"context"
	"net/http"
	"net/netip"

	anvilhttp "github.com/alexchangmy/anvil/http"
)

func proxyHandler(router http.Handler) (http.Handler, error) {
	// doc-example:begin http-trusted-proxy-1
	return anvilhttp.ApplyMiddleware(router,
		anvilhttp.TrustedProxy(anvilhttp.TrustedProxyConfig{
			Proxies: []netip.Prefix{
				netip.MustParsePrefix("10.20.0.0/24"),
			},
			Headers: []anvilhttp.ProxyHeader{
				anvilhttp.ForwardedHeader(),
				anvilhttp.XForwardedForHeader(),
			},
		}),
	)
	// doc-example:end http-trusted-proxy-1
}

func clientAddress(ctx context.Context) netip.Addr {
	// doc-example:begin http-trusted-proxy-2
	return anvilhttp.ClientIP(ctx) // netip.Addr from the service's context
	// doc-example:end http-trusted-proxy-2
}
