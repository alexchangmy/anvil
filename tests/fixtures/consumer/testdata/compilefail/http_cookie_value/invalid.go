package invalid

import (
	"context"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

var cookie = anvilhttp.DefineCookie("flag", anvilhttp.BoolCookie[bool](), anvilhttp.DefaultCookieOptions())
var incompatible int
var _ = cookie.Set(context.Background(), nil, incompatible)
