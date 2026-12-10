package invalid

import (
	anvilhttp "github.com/alexchangmy/anvil/http"
	"net/netip"
)

var address netip.Addr
var _ = anvilhttp.TrustedProxyConfig{Proxies: []netip.Prefix{address}}
