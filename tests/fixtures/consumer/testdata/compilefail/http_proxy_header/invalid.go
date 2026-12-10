package invalid

import anvilhttp "github.com/alexchangmy/anvil/http"

var name anvilhttp.HeaderName
var _ = anvilhttp.TrustedProxyConfig{Headers: []anvilhttp.ProxyHeader{name}}
