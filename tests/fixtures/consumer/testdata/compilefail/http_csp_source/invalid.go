package invalid

import anvilhttp "github.com/alexchangmy/anvil/http"

var _ = anvilhttp.CSPPolicy{ScriptSrc: []anvilhttp.CSPSource{anvilhttp.FrameDeny}}
