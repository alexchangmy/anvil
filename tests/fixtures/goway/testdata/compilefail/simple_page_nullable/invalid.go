package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

type a struct{}
type b struct{}

var source = rows.AsTransaction[a](rows.TransactionOf(rows.ModelRecord(models.Users.Query())), "users_alias")
var selected = rows.SelectTransactionValue(source, expr.AsSelected(expr.Row(expr.At(rows.TransactionScope(source), models.Users.ID))))
var c = rows.CursorFor(rows.ModelRecord(models.Users.Query()))
var normal = rows.Read(rows.SelectValue(models.Users.Query(), models.Users.Email))
var input = rows.As[a](models.Users.Query(), "u")
var other = rows.As[b](models.Orders.Query(), "o")

func invalid() {
	p, _ := rows.Read(rows.SelectValue(models.Users.Query(), models.Users.Nickname)).SimplePaginate(nil, nil, orm.PageRequest{})
	var _ orm.SimplePage[string] = p
}
