package invalid

import (
	"github.com/alexchangmy/anvil/imaging"
	"github.com/alexchangmy/anvil/storage"
)

func invalid(media storage.MediaType) { _ = imaging.NewPlan().Format(media) }
