package invalid

import anvilhttp "github.com/alexchangmy/anvil/http"

func invalid(value float64) { _, _ = anvilhttp.FloatPath[float32]().Format(value) }
