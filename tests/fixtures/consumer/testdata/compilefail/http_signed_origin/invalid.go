package invalid

import (
	"context"
	"time"

	"anvil.test/consumer/httpkernel"
	"anvil.test/consumer/httpsigned"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

var links httpsigned.Links
var origin anvilhttp.HeaderName = "https://example.test"
var _, _ = anvilhttp.SignedRouteURL(links.Asset, context.Background(), origin, httpkernel.AssetPath{}, time.Time{})
