package json_functions

import (
	"anvil.test/goway/models/jsonpaths"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/codec"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
	"github.com/alexchangmy/anvil/value"
)

type result struct {
	Kind     database.JSONKind
	Length   value.Nullable[int64]
	Contains value.Nullable[bool]
}
type fields struct {
	rows.Row[result]
	Kind     rows.Field[result, database.JSONKind]
	Length   rows.Field[result, value.Nullable[int64]]
	Contains rows.Field[result, value.Nullable[bool]]
}

var schema = rows.Define(func(b rows.Builder[result], r *result) fields {
	return fields{b.Row(), rows.FieldOf(b, &r.Kind, orm.Codec(codec.String[database.JSONKind]().Validated(database.JSONKind.Validate))), rows.NullableNumberOf(b, &r.Length), rows.FieldOf(b, &r.Contains, orm.Codec(codec.Nullable(codec.Bool[bool]())))}
})

func Run(ctx context.Context, db database.Executor) ([]result, error) {
	d := jsonpaths.Documents
	return rows.Read(rows.Select(rows.FromModel(d.Query()), schema, rows.MapSelected(schema.Kind, expr.JSONTypeValue(expr.AsSelected(expr.Row(expr.Value(d.Settings))))), rows.MapSelected(schema.Length, expr.JSONLengthValue(expr.AsSelected(expr.Row(expr.Value(d.Tags))))), rows.MapSelected(schema.Contains, expr.AsSelected(expr.JSONContainsNullable(expr.Value(d.Backup), expr.NullableRow(expr.Value(d.Settings))))))).All(ctx, db)
}
