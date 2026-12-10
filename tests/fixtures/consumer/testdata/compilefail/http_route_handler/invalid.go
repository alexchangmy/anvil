package invalid

import (
	"net/http"

	anvilhttp "github.com/alexchangmy/anvil/http"
)

type UserPath struct{ Name string }
type OrderPath struct{ Name string }

func invalid(route anvilhttp.Route[UserPath]) {
	_ = anvilhttp.HandleRaw[UserPath](route, func(http.ResponseWriter, *http.Request, OrderPath) {})
}
