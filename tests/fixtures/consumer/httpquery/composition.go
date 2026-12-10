package httpquery

import anvilhttp "github.com/alexchangmy/anvil/http"

// SearchWindow reuses generated domain filters and adds a concrete page size.
// Framework pagination composes its own page fields through the same APIs.
// doc-example:begin composed-search-window
type SearchWindow struct {
	Filters SearchInput
	Size    int
}

func composeSearchWindow(filters anvilhttp.Query[SearchInput]) anvilhttp.Query[SearchWindow] {
	return anvilhttp.MergeQueries(
		anvilhttp.EmbedQuery(filters, func(input *SearchWindow) *SearchInput { return &input.Filters }),
		anvilhttp.DefineQuery(anvilhttp.DefaultQueryParam("size", anvilhttp.IntegerQuery[int](), 20, func(input *SearchWindow) *int { return &input.Size })),
	)
}

// doc-example:end composed-search-window

var SearchWindowParameters = composeSearchWindow(SearchInputDescriptor())
