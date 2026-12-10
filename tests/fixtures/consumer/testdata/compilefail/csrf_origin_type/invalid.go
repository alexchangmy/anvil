package invalid

import (
	anvilhttp "github.com/alexchangmy/anvil/http"
)

func bad() { _ = anvilhttp.CSRFConfig{TrustedOrigins: []string{"https://example.test"}} }
