package httpquery

import (
	"context"
	"net/http"

	anvilhttp "github.com/alexchangmy/anvil/http"
)

func normalizeQuery(ctx context.Context, request *http.Request, parameters anvilhttp.Query[SearchInput]) (string, error) {
	// doc-example:begin http-queries-1
	limits := anvilhttp.QueryLimits{Bytes: 4096, Pairs: 64, Issues: 8}

	input, err := anvilhttp.DecodeQuery(parameters, ctx, request.URL.RawQuery, limits)
	if err != nil {
		return "", err
	}

	// input.User retains model.ID[models.User].
	// input.Search distinguishes omission from an explicitly empty string.
	// input.Statuses is an ordinary []models.Status.
	return anvilhttp.EncodeQuery(parameters, ctx, input, limits)
	// doc-example:end http-queries-1
}
