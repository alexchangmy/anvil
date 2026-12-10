package invalid

import (
	h "github.com/alexchangmy/anvil/http"
	"io"
	"strings"
)

var wrong = h.DownloadContent{Body: io.NopCloser(strings.NewReader("file"))}
