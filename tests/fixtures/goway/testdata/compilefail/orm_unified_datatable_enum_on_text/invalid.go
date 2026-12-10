package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/datatable"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/validation"
)

type row struct{ S models.Status }

var tc orm.Text[models.User, models.Status]
var _ = datatable.Enum(validation.DefineBinding("s", func(r *row) *models.Status { return &r.S }), "f.s", tc, anvilhttp.EnumQuery[models.Status, *models.Status](models.StatusActive.EnumDescriptor()))
