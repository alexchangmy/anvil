package invalid

import anvilhttp "github.com/alexchangmy/anvil/http"

var referrer anvilhttp.ReferrerPolicy
var _ = anvilhttp.SecurityHeadersConfig{Frame: referrer}
