package invalid

import "github.com/alexchangmy/anvil/foundation"

func invalidResult(s foundation.Resolver) {
	var items []string
	items, _ = foundation.ResolveAll[int](s)
	_ = items
}
