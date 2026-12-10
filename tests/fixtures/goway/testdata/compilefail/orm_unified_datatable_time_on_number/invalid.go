package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/datatable"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/temporal"
	"github.com/alexchangmy/anvil/validation"
)

type row struct{ T temporal.DateTime }

var _ = datatable.Time(validation.DefineBinding("t", func(r *row) *temporal.DateTime { return &r.T }), "f.t", models.Users.Age, anvilhttp.TextQuery[temporal.DateTime, *temporal.DateTime]())
