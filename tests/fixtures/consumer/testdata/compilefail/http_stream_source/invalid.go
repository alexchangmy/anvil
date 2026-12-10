package invalid

import (
	"context"
	h "github.com/alexchangmy/anvil/http"
)

var bad = h.StreamFrom(func(context.Context) (h.DownloadContent, error) { return h.DownloadContent{}, nil })
