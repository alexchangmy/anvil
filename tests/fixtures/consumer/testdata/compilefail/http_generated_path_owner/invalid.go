package invalid

import (
	"anvil.test/consumer/httpkernel"
	http "github.com/alexchangmy/anvil/http"
)

var _, _ = http.RouteURL[httpkernel.UserPath](httpkernel.ShowUser, httpkernel.AssetPath{})
