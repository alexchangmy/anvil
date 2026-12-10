// Package testkit exercises the production Anvil lifecycle with test-owned
// cleanup. Feature-specific fakes and clients are added with those features.
package testkit

import (
	"context"
	"testing"

	"github.com/alexchangmy/anvil/foundation"
)

// Start builds and boots the supplied production bootstrap and registers cleanup
// before startup, so partial boot failures also release acquired resources.
func Start(t testing.TB, builder *foundation.Builder) *foundation.App {
	t.Helper()
	app, err := builder.Build(t.Context())
	if err != nil {
		t.Fatalf("build Anvil application: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), app.ShutdownTimeout())
		defer cancel()
		if err := app.Shutdown(ctx); err != nil {
			t.Errorf("shutdown Anvil application: %v", err)
		}
	})
	if err := app.Start(t.Context()); err != nil {
		t.Fatalf("start Anvil application: %v", err)
	}
	return app
}
