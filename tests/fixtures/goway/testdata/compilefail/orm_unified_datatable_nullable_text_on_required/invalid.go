package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/datatable"
	"github.com/alexchangmy/anvil/validation"
	"github.com/alexchangmy/anvil/value"
)

type row struct{ S value.Nullable[string] }

var _ = datatable.NullableText(validation.DefineBinding("s", func(r *row) *value.Nullable[string] { return &r.S }), "f.s", models.Users.Email)
