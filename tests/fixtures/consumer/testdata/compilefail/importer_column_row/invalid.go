package invalid

import (
	"anvil.test/consumer/reporting"
	"github.com/alexchangmy/anvil/datatable/importer"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

var invalid = importer.Spec[reporting.MemberImport]{Columns: []importer.Column[reporting.MemberImport]{
	importer.Field("Label", anvilhttp.StringQuery[string](), func(row *reporting.OrderRow, v string) { row.Label = v }),
}}
