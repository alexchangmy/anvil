package invalid

import (
	"anvil.test/goway/models/sensitive"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/datatable"
	"github.com/alexchangmy/anvil/validation"
)

type row struct{ S string }

var col orm.ColumnHandle[sensitive.Vault, string, string, string, orm.RequiredEncryptedKind, orm.OrdinaryRole]
var _ = datatable.Text(validation.DefineBinding("s", func(r *row) *string { return &r.S }), "f.s", col)
