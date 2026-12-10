package invalid

import "github.com/alexchangmy/anvil/model"

type User struct{}
type Order struct{}

var invalid = model.ID[User](model.ID[Order]{})
