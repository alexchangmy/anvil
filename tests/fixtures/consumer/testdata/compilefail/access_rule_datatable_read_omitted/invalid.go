package invalid

import (
	"anvil.test/consumer/reporting"
	"github.com/alexchangmy/anvil/datatable"
	http "github.com/alexchangmy/anvil/http"
)

var config datatable.RoutesConfig[reporting.Operator, reporting.Authority]
var _, _ = datatable.Routes(http.Scope{}, reporting.NumericLevels, config)
