package http

import (
	"log/slog"
	stdhttp "net/http"

	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/fault"
	"github.com/alexchangmy/anvil/internal/safeerror"
	"github.com/alexchangmy/anvil/internal/statementlog"
)

// StatementDetectorMiddlewareID identifies the opt-in per-request N+1 diagnostic.
const StatementDetectorMiddlewareID MiddlewareID = "anvil.database.statement_shapes"

// StatementDetector begins a scope per request and logs redacted shape violations
// after the handler returns. Install the same detector on the database pools.
// Example: builder.Use(http.StatementDetector(detector,logger)).
func StatementDetector(detector *database.StatementDetector, logger *slog.Logger) Middleware {
	return defineReplayMiddleware(StatementDetectorMiddlewareID, func(next stdhttp.Handler) (stdhttp.Handler, error) {
		if detector == nil || logger == nil {
			return nil, safeerror.NewFault(fault.Invalid, "statement detector middleware requires detector and logger")
		}
		return stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
			ctx, scope := detector.Begin(r.Context())
			defer statementlog.Report(ctx, logger, scope)
			next.ServeHTTP(w, r.WithContext(ctx))
		}), nil
	})
}
