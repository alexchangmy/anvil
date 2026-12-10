package invalid

import (
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
)

type User struct{}
type Order struct{}
type UserPath struct{ ID model.ID[User] }

func invalid(route anvilhttp.Route[UserPath], id model.ID[Order]) {
	_, _ = anvilhttp.RouteURL(route, UserPath{ID: id})
}
