package httpsecurity

import (
	"net/http"
	"net/netip"
	"time"

	"anvil.test/consumer/httpendpoints"
	"anvil.test/consumer/httpmiddleware"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/value"
)

// PublicHandler supplies an approved URL base to the existing typed endpoint.
func PublicHandler(service httpendpoints.Service) (http.Handler, error) {
	router, err := httpmiddleware.Router(httpendpoints.Update, service.Update)
	if err != nil {
		return nil, err
	}
	proxy := anvilhttp.TrustedProxyConfig{
		// Loopback trust is specific to this independent test consumer.
		Proxies:       []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8"), netip.MustParsePrefix("::1/128")},
		Headers:       []anvilhttp.ProxyHeader{anvilhttp.XForwardedForHeader()},
		OriginHeaders: []anvilhttp.ProxyOriginHeader{anvilhttp.XForwardedOriginHeaders()},
	}
	public := anvilhttp.PublicURLConfig{
		AllowedOrigins: []anvilhttp.Origin{"https://app.example.test", "http://alias.example.test"},
		Canonical:      value.Set(anvilhttp.Origin("https://app.example.test")),
	}
	security := anvilhttp.DefaultSecurityHeadersConfig()
	security.HSTS = value.Set(anvilhttp.HSTSPolicy{MaxAge: 24 * time.Hour})
	return anvilhttp.ApplyMiddleware(router, anvilhttp.TrustedProxy(proxy), anvilhttp.PublicURLs(public), anvilhttp.SecurityHeaders(security))
}
