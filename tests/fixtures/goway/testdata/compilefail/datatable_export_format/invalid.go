package invalid

import (
	"github.com/alexchangmy/anvil/datatable"
	"github.com/alexchangmy/anvil/storage"
)

func invalid(media storage.MediaType) { _ = datatable.ExportOptions{Format: media} }
