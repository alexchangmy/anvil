package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/datatable"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/validation"
	"github.com/alexchangmy/anvil/value"
)

type row struct{ S value.Nullable[models.Status] }

var _ = datatable.NullableEnum(validation.DefineBinding("s", func(r *row) *value.Nullable[models.Status] { return &r.S }), "f.s", models.Users.Status, anvilhttp.EnumQuery[models.Status, *models.Status](models.StatusActive.EnumDescriptor()))
