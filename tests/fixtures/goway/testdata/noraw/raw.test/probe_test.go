package rawtest_test

import (
	"context"
	db "github.com/alexchangmy/anvil/database"
)

func Reference(ctx context.Context, ex db.Executor) {
	_, _ = ex.Exec(ctx, "private_sql_canary") // want database.Exec
}
