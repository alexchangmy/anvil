package invalid

import "github.com/alexchangmy/anvil/auth"

func bad(name auth.GuardName) { _ = auth.Credential{Name: name} }
