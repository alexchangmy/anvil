package invalid

import anvilhttp "github.com/alexchangmy/anvil/http"

var header anvilhttp.HeaderName
var _ = anvilhttp.PublicURLConfig{AllowedOrigins: []anvilhttp.Origin{header}}
