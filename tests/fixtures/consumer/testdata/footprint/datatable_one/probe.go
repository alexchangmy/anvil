package datatable_one

import (
	"context"

	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/contract"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
	"github.com/alexchangmy/anvil/datatable"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/validation"
)

type EmailRow struct {
	ID      model.ID[models.User] `json:"id"`
	Address string                `json:"address"`
}

func EmailTable() datatable.Registration {
	idField := validation.DefineBinding("id", func(row *EmailRow) *model.ID[models.User] { return &row.ID })
	id := expr.Row(expr.Value(models.Users.ID))
	addressField := validation.DefineBinding("address", func(row *EmailRow) *string { return &row.Address })
	address := expr.Trim(expr.Value(models.Users.Email))
	return datatable.Define(datatable.Spec[models.User, EmailRow, struct{}]{
		ID: "probe.datatable_one.email",
		Row: contract.DefineJSON[EmailRow](contract.Schema{Root: "EmailRow", Types: []contract.Type{
			{ID: "EmailRow", Kind: contract.ObjectKind, Properties: []contract.Property{{Name: "id", Type: "string", Required: true}, {Name: "address", Type: "string", Required: true}}},
			{ID: "string", Kind: contract.StringKind},
			{ID: "integer", Kind: contract.IntegerKind, Bits: 64, Signed: true},
		}}),
		Columns: []datatable.ColumnRegistration[models.User, EmailRow]{
			datatable.Column(idField, "probe.datatable_one.email.id", expr.AsSelected(id), datatable.SortBy(expr.AsSelected(id))),
			datatable.Column(addressField, "probe.datatable_one.email.address", expr.AsSelected(address), datatable.SortBy(expr.AsSelected(address)), datatable.FilterBy(datatable.Where(anvilhttp.StringQuery[string](), expr.TextFilter(address))), datatable.Searchable(address)),
		},
		Stable:    []expr.ProjectionOrder[models.User]{expr.Asc(expr.Value(models.Users.ID))},
		Authorize: func(context.Context, struct{}, datatable.Action) error { return nil },
		Source: func(context.Context, struct{}) (rows.SelectionSource[models.User], error) {
			return rows.From(models.Users.Query()), nil
		},
	}).Registration()
}
