package httpkernel

import (
	"anvil.test/consumer/models"

	anvilhttp "github.com/alexchangmy/anvil/http"
)

func userURL(user models.User) (string, error) {
	// doc-example:begin generated-user-url
	ShowUser := anvilhttp.DefineRoute(
		anvilhttp.RouteSpec{ID: "users.show", Method: anvilhttp.GET, Access: anvilhttp.Public},
		UserPathDescriptor(),
	)
	ShowUser = anvilhttp.ConfigureRoute(ShowUser, anvilhttp.Within(anvilhttp.DefineScope("/api", "api")))
	return anvilhttp.RouteURL(ShowUser, UserPath{User: user.ID})
	// doc-example:end generated-user-url
}
