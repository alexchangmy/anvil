package invalid

import (
	"github.com/alexchangmy/anvil/contract/manifest"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

var invalid = manifest.Sources{HTTP: anvilhttp.StaticPath("/")}
