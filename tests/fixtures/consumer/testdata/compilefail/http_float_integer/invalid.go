package invalid

import anvilhttp "github.com/alexchangmy/anvil/http"

var _ = anvilhttp.FloatQuery[uint64]()
