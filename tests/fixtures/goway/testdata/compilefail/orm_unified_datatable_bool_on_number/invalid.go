package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/datatable"
	"github.com/alexchangmy/anvil/validation"
)

type row struct{ B bool }

var _ = datatable.Bool(validation.DefineBinding("b", func(r *row) *bool { return &r.B }), "f.b", models.Users.Age)
