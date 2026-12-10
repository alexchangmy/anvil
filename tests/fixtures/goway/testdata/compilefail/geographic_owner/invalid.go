package invalid

import (
	"anvil.test/goway/models/scalars"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

type other struct{}

func invalid() {
	_ = expr.SphericalDistance(expr.Value(scalars.Records.Latitude), expr.At(rows.Scope(rows.As[other](scalars.Records.Query(), "s")), scalars.Records.Latitude), expr.GeographicPoint{})
}
