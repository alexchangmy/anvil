package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/datatable"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/validation"
)

type row struct{ N int64 }

var col orm.Column[models.User, int64]
var _ = datatable.Number(validation.DefineBinding("n", func(r *row) *int64 { return &r.N }), "f.n", col, anvilhttp.IntegerQuery[int64]())
