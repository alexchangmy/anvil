package reporting

import (
	"context"
	"io"

	"github.com/alexchangmy/anvil/datatable/importer"
	"github.com/alexchangmy/anvil/decimal"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/validation"
	"github.com/alexchangmy/anvil/value"
)

// MemberImport is one row of an uploaded member list. It is transport input,
// not a persistence model; the import handler owns tenant scope and writes.
type MemberImport struct {
	Name     string
	Nickname value.Nullable[string]
	State    State
	Balance  decimal.Decimal
}

// MemberImports maps spreadsheet headings onto MemberImport and validates each
// completely parsed row before the handler receives it.
var MemberImports = memberImports()

// doc-example:begin datatable-5
func memberImports() importer.Definition[MemberImport] {
	text := anvilhttp.StringQuery[string]()
	name := validation.DefineField("name", func(row MemberImport) string { return row.Name })
	return importer.Define(importer.Spec[MemberImport]{
		Columns: []importer.Column[MemberImport]{
			importer.Field("Name", text, func(row *MemberImport, v string) { row.Name = v }),
			importer.NullableField("Nickname", text, func(row *MemberImport, v value.Nullable[string]) { row.Nickname = v }),
			importer.Field("State", anvilhttp.EnumQuery[State, *State](Active.EnumDescriptor()), func(row *MemberImport, v State) { row.State = v }),
			importer.Field("Balance", anvilhttp.TextQuery[decimal.Decimal, *decimal.Decimal](), func(row *MemberImport, v decimal.Decimal) { row.Balance = v }),
		},
		Rules: []validation.Rule[MemberImport]{validation.Rules(name, validation.NonBlank[string](), validation.MaxLength[string](80))},
	})
}

// doc-example:end datatable-5

// doc-example:begin datatable-6
func ImportMembers(ctx context.Context, upload io.Reader, handle func(context.Context, []importer.Row[MemberImport]) error) (importer.Report, error) {
	return MemberImports.Run(ctx, importer.CSVSource(upload), handle)
}

// doc-example:end datatable-6
