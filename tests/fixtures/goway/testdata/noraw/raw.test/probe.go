package rawtest

import (
	"context"
	db "github.com/alexchangmy/anvil/database"
)

func Run(ctx context.Context, ex db.Executor) {
	_, _ = ex.Query(ctx, "private_sql_canary") // want database.Query
}
