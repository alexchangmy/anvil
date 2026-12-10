package httpsecurity

import (
	"context"
	"net/http"
	"net/netip"

	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/value"
)

func publicHandler(router http.Handler, proxy anvilhttp.TrustedProxyConfig, security anvilhttp.SecurityHeadersConfig) (http.Handler, error) {
	// doc-example:begin http-public-urls-1
	public := anvilhttp.PublicURLConfig{
		AllowedOrigins: []anvilhttp.Origin{
			"https://app.example.test",
			"http://alias.example.test",
		},
		Canonical: value.Set(anvilhttp.Origin("https://app.example.test")),
	}
	return anvilhttp.ApplyMiddleware(router,
		anvilhttp.TrustedProxy(proxy),
		anvilhttp.PublicURLs(public),
		anvilhttp.SecurityHeaders(security),
	)
	// doc-example:end http-public-urls-1
}

func tenantOrigins() anvilhttp.PublicURLConfig {
	// doc-example:begin http-public-urls-2
	public := anvilhttp.PublicURLConfig{
		AllowedOrigins:  []anvilhttp.Origin{"https://app.example.com"},
		AllowedPatterns: []anvilhttp.OriginPattern{"https://*.tenants.example.com"},
		ExemptPaths:     []string{"/healthz", "/readyz"},
	}
	// doc-example:end http-public-urls-2
	return public
}

func absoluteURL(ctx context.Context, endpoint anvilhttp.Endpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, anvilhttp.NoContent], path anvilhttp.NoPath, query anvilhttp.NoQuery) (string, error) {
	// doc-example:begin http-public-urls-3
	relative, err := endpoint.URL(ctx, path, query)
	if err != nil {
		return "", err
	}
	return anvilhttp.PublicURL(ctx, relative)
	// doc-example:end http-public-urls-3
}

func originProxy() anvilhttp.TrustedProxyConfig {
	// doc-example:begin http-public-urls-4
	proxy := anvilhttp.TrustedProxyConfig{
		Proxies: []netip.Prefix{netip.MustParsePrefix("10.20.0.0/16")},
		Headers: []anvilhttp.ProxyHeader{anvilhttp.ForwardedHeader()},
		OriginHeaders: []anvilhttp.ProxyOriginHeader{
			anvilhttp.ForwardedOriginHeader(),
		},
	}
	// doc-example:end http-public-urls-4
	return proxy
}
