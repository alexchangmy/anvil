package compilefail

import "github.com/alexchangmy/anvil/foundation"

var _ = foundation.Contribute(nil, foundation.NewCollection[[]byte]("bytes"), "entry", func(foundation.Resolver) (string, error) { return "wrong", nil })
