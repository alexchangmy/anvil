package invalid

import h "github.com/alexchangmy/anvil/http"

var wrong = h.FallbackConfig{Exclude: []string{"/api"}}
