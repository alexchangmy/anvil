package variant_test

import (
	"context"

	"anvil.test/goway/testdata/noraw/variant"
	"anvil.test/goway/testdata/noraw/variant/helper"
	db "github.com/alexchangmy/anvil/database"
)

type runner interface {
	Query(context.Context, string, ...any) (int, error)
}

func Reference(ctx context.Context, ex db.Executor, r runner) {
	variant.Use(helper.Value())
	_, _ = ex.Exec(ctx, "private_sql_canary") // want database.Exec
	_, _ = r.Query(ctx, "private_sql_canary") // want database.Query
	call := ex.Exec
	_, _ = call(ctx, "private_sql_canary") // want database.Exec
}
