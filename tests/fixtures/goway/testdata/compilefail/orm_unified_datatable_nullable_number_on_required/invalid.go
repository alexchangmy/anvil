package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/datatable"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/validation"
	"github.com/alexchangmy/anvil/value"
)

type row struct{ N value.Nullable[int] }

var _ = datatable.NullableNumber(validation.DefineBinding("n", func(r *row) *value.Nullable[int] { return &r.N }), "f.n", models.Users.Age, anvilhttp.IntegerQuery[int]())
