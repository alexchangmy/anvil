package invalid

import (
	"github.com/alexchangmy/anvil/storage"
	"github.com/alexchangmy/anvil/value"
)

var invalid = storage.PutOptions{Checksum: value.Set("not a typed checksum")}
