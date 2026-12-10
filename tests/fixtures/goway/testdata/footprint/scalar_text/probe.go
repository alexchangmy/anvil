package scalar_text

import (
	"anvil.test/goway/models"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
	"github.com/alexchangmy/anvil/value"
)

type result struct {
	Name   string
	Nick   value.Nullable[string]
	Length int64
}
type fields struct {
	rows.Row[result]
	Name   rows.Field[result, string]
	Nick   rows.Field[result, value.Nullable[string]]
	Length rows.Field[result, int64]
}

var schema = rows.Define(func(b rows.Builder[result], r *result) fields {
	return fields{b.Row(), rows.TextOf(b, &r.Name), rows.NullableTextOf(b, &r.Nick), rows.NumberOf(b, &r.Length)}
})

func Run(ctx context.Context, db database.Executor) ([]result, error) {
	name := expr.Lower(expr.Trim(expr.Value(models.Users.Email)))
	nick := expr.SubstringNullable(expr.Value(models.Users.Nickname), 1, 3)
	q := rows.Select(rows.FromModel(models.Users.Query()), schema, rows.MapSelected(schema.Name, expr.AsSelected(name)), rows.MapSelected(schema.Nick, expr.AsSelected(nick)), rows.MapSelected(schema.Length, expr.AsSelected(expr.Length(name)))).Where(expr.TextIContains(name, "@example"))
	return rows.Read(q).All(ctx, db)
}
