package caching

import (
	"context"

	"github.com/alexchangmy/anvil/cache"
)

// doc-example:begin invalidate-namespace
// InvalidateSnapshots clears this application's cache namespace across instances.
// Handles remain bound; later reads/loaders preserve their concrete model/DTO types.
func InvalidateSnapshots(ctx context.Context, store *cache.Store) error {
	return store.Invalidate(ctx)
}

// doc-example:end invalidate-namespace
