package invalid

import h "github.com/alexchangmy/anvil/http"

var media h.MediaType = "text/html"
var bad = h.SPAConfig{Index: media}
