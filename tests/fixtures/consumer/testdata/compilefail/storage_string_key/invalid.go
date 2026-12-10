package invalid

import (
	"context"
	"github.com/alexchangmy/anvil/storage"
)

func invalid(disk *storage.Disk, key string) {
	_, _ = disk.Stat(context.Background(), key, storage.ReadOptions{})
}
