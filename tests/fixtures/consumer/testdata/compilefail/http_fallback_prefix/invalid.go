package invalid

import h "github.com/alexchangmy/anvil/http"

func wrong() { h.DefineFallback("wrong", "/", nil, h.DefaultFallbackConfig()) }
