package invalid

import "github.com/alexchangmy/anvil/httpclient"

func invalid(r httpclient.Request) { _ = r.WithBody([]byte("body")) }
