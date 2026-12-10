package invalid

import (
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/validation"
	"github.com/alexchangmy/anvil/value"
)

type User struct{}
type Order struct{}
type Input struct {
	User value.Optional[model.ID[User]]
}

var field = validation.DefineField("user", func(v Input) value.Optional[model.ID[User]] { return v.User })
var _ = validation.Rules(field, validation.Required[model.ID[Order]]())
