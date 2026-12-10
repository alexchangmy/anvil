package invalid

import (
	anvilhttp "github.com/alexchangmy/anvil/http"
)

func bad() {
	config := anvilhttp.DefaultBrowserSessionConfig()
	config.Cookie = anvilhttp.HeaderName("session")
}
