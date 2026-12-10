package invalid

import (
	"anvil.test/goway/models/scalars"
	"github.com/alexchangmy/anvil/datatable"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/temporal"
	"github.com/alexchangmy/anvil/validation"
	"github.com/alexchangmy/anvil/value"
)

type row struct {
	T value.Nullable[temporal.DateTime]
}

var _ = datatable.NullableTime(validation.DefineBinding("t", func(r *row) *value.Nullable[temporal.DateTime] { return &r.T }), "f.t", scalars.Records.Instant, anvilhttp.TextQuery[temporal.DateTime, *temporal.DateTime]())
