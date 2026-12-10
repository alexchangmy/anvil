package invalid

import anvilhttp "github.com/alexchangmy/anvil/http"

type UserPath struct{ Name string }
type OrderPath struct{ Name string }

func invalid(route anvilhttp.Route[UserPath], path OrderPath) {
	_, _ = anvilhttp.RouteURL[UserPath](route, path)
}
