package invalid

import (
	"context"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/storage"
	storagehttp "github.com/alexchangmy/anvil/storage/http"
)

func invalid(disk *storage.Disk, key storage.ObjectKey) func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (string, error) {
	return func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (string, error) {
		return storagehttp.Download(disk, key, storage.ReadOptions{}), nil
	}
}
