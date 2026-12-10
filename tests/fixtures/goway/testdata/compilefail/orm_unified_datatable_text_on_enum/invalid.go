package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/datatable"
	"github.com/alexchangmy/anvil/validation"
)

type row struct{ S models.Status }

var _ = datatable.Text(validation.DefineBinding("s", func(r *row) *models.Status { return &r.S }), "f.s", models.Users.Status)
