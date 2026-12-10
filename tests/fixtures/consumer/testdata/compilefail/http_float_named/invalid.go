package invalid

import (
	"anvil.test/consumer/httpquery"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

type Longitude float32

func invalid(value Longitude) { _, _ = anvilhttp.FloatQuery[httpquery.Latitude]().Format(value) }
