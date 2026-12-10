package invalid

import (
	"github.com/alexchangmy/anvil/contract/manifest"
	"github.com/alexchangmy/anvil/openapi"
)

func invalid() { _, _ = openapi.Render(&manifest.Document{}, openapi.Options{}) }
