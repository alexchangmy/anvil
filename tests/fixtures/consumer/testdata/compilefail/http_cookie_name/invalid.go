package invalid

import anvilhttp "github.com/alexchangmy/anvil/http"

var name anvilhttp.HeaderName
var _ = anvilhttp.DefineCookie(name, anvilhttp.StringCookie[string](), anvilhttp.DefaultCookieOptions())
