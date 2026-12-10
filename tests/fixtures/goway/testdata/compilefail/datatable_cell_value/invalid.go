package invalid

import (
	"anvil.test/goway/reporting"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/datatable"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/validation"
)

var cell = datatable.ScalarCell(anvilhttp.IntegerQuery[int64]())
var invalid = datatable.Column(validation.DefineBinding("name", func(r *reporting.Member) *string { return &r.Name }), "reports.name", expr.AsSelected(expr.TextRow(reporting.Members.Name)), datatable.ExportAs[reporting.Member, string](expr.AsSelected(expr.TextRow(reporting.Members.Name)), cell))
