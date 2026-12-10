package invalid

import "github.com/alexchangmy/anvil/httpclient"

func invalid(name string) { _ = httpclient.DefaultConfig(name) }
