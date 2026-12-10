package invalid

import "github.com/alexchangmy/anvil/contract/manifest"

func invalid(identity string) { _ = manifest.Payload{Type: identity} }
