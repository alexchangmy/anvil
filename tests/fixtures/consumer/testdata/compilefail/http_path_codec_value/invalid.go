package invalid

import (
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
)

type User struct{}
type Order struct{}
type UserPath struct{ ID model.ID[User] }

var invalid = anvilhttp.Param[UserPath, model.ID[User]]("user", anvilhttp.ModelIDPath[Order](), func(path *UserPath) *model.ID[User] { return &path.ID })
