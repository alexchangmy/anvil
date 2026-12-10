package invalid

import anvilhttp "github.com/alexchangmy/anvil/http"

var _ = anvilhttp.CSPPolicy{Sandbox: []anvilhttp.CSPSandboxToken{anvilhttp.CSPSelf()}}
