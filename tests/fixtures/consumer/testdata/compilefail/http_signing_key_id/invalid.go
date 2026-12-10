package invalid

import anvilhttp "github.com/alexchangmy/anvil/http"

var name anvilhttp.CookieName
var _ = anvilhttp.SigningKey{ID: name}
