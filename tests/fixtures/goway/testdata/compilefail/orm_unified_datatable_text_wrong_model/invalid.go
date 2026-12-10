package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/datatable"
	"github.com/alexchangmy/anvil/validation"
)

type row struct{ S string }

var _ datatable.ColumnRegistration[models.User, row] = datatable.Text(validation.DefineBinding("s", func(r *row) *string { return &r.S }), "f.s", models.WriteRecords.Name)
