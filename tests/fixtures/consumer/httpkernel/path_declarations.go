package httpkernel

import (
	"anvil.test/consumer/models"

	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
)

// UserPath declares a model-specific route key without handwritten codec wiring.
//
// doc-example:begin user-path-declaration

//anvil:path pattern=/users/{user}
type UserPath struct {
	User model.ID[models.User]
}

// doc-example:end user-path-declaration

// UserFeedPath reuses the imported enum's generated membership validation.
//
//anvil:path pattern=/users/status/{state}/{page}
type UserFeedPath struct {
	Status models.Status `path:"state"`
	Page   uint16
}

// doc-example:begin asset-path-declaration

//anvil:path pattern=/assets/{file...}
type AssetPath struct {
	File string
}

// doc-example:end asset-path-declaration

// ShowUser is intentionally handwritten and references a generated descriptor.
// A fresh checkout must generate successfully before this symbol can compile.
var ShowUser = func() anvilhttp.Route[UserPath] {
	usersShowRoute := anvilhttp.DefineRoute(
		anvilhttp.RouteSpec{ID: "users.show", Method: anvilhttp.GET, Access: anvilhttp.Public},
		UserPathDescriptor(),
	)
	return anvilhttp.ConfigureRoute(usersShowRoute, anvilhttp.Within(anvilhttp.DefineScope("/api", "api")))
}()
