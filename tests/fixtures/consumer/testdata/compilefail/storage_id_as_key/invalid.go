package invalid

import (
	"context"
	"github.com/alexchangmy/anvil/storage"
)

func invalid(disk *storage.Disk, id storage.DiskID) {
	_, _ = disk.Stat(context.Background(), id, storage.ReadOptions{})
}
