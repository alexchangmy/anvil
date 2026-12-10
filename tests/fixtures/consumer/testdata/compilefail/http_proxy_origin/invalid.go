package invalid

import anvilhttp "github.com/alexchangmy/anvil/http"

var _ = anvilhttp.TrustedProxyConfig{OriginHeaders: []anvilhttp.ProxyOriginHeader{anvilhttp.ForwardedHeader()}}
