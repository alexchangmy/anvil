package invalid

import anvilhttp "github.com/alexchangmy/anvil/http"

var level anvilhttp.BrotliQuality = 4
var _ = anvilhttp.GzipCompression(level)
