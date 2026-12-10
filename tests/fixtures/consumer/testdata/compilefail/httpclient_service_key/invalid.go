package invalid

import (
	"github.com/alexchangmy/anvil/foundation"
	"github.com/alexchangmy/anvil/httpclient"
)

var _ = httpclient.Module("client", foundation.NewKey[string]("client"), httpclient.DefaultConfig("client"), nil, nil)
