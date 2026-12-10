package invalid

import (
	"anvil.test/consumer/httpquery"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

var _ = anvilhttp.Query[httpquery.OtherInput](httpquery.SearchParameters)
