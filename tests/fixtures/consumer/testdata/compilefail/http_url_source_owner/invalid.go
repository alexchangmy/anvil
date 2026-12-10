package invalid

import anvilhttp "github.com/alexchangmy/anvil/http"

type First string
type Second string

var _ anvilhttp.PathCodec[First] = anvilhttp.URLType("app.Second", anvilhttp.StringPath[Second]())
