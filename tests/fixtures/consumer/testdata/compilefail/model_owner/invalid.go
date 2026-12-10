package invalid

import "github.com/alexchangmy/anvil/model"

type User struct{}
type Order struct{}

func takesUser(model.ID[User]) {}
func invalid()                 { takesUser(model.ID[Order]{}) }
