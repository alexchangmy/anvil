package invalid

import anvilhttp "github.com/alexchangmy/anvil/http"

var wrongDigest [48]byte
var _ = anvilhttp.CSPSHA256(wrongDigest)
