package invalid

import (
	f "anvil.test/consumer/transactionqueries"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

type a struct{}
type b struct{}

var source = rows.AsTransaction[a](rows.TransactionOf(rows.ModelRecord(f.Records.Query())), "records_alias")
var fields = rows.TransactionScope(source)
var selected = rows.SelectTransactionValue(source, expr.AsSelected(expr.Row(expr.At(fields, f.Records.ID))))
var _ context.Context
var _ *database.Tx

var nullable = rows.SelectTransactionValue(source, expr.AsSelected(expr.NullableRow(expr.At(fields, f.Records.ID))))
var _ = rows.TransactionInQuery(expr.At(fields, f.Records.ID), nullable)
