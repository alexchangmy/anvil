package invalid

import (
	"context"
	h "github.com/alexchangmy/anvil/http"
	"io"
)

var wrong = h.DownloadFrom(func(context.Context) (io.ReadSeekCloser, error) { return nil, nil })
