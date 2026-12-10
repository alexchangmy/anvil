package invalid

import anvilhttp "github.com/alexchangmy/anvil/http"

var method anvilhttp.Method
var _ = anvilhttp.CORSConfig{Headers: []anvilhttp.HeaderName{method}}
