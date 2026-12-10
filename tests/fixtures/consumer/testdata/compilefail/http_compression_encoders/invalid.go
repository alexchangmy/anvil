package invalid

import anvilhttp "github.com/alexchangmy/anvil/http"

var _ = anvilhttp.CompressionConfig{Encoders: []anvilhttp.HeaderName{"gzip"}}
