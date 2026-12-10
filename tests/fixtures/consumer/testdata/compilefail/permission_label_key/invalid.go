package invalid

import "github.com/alexchangmy/anvil/auth"

func invalid(p auth.Permission[int], key string) { _ = p.WithLabelKey(key) }
