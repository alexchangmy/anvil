package invalid

import (
	"context"
	h "github.com/alexchangmy/anvil/http"
)

func wrong(endpoint h.Endpoint[h.NoPath, h.NoQuery, h.NoBody, h.Download]) {
	endpoint.Handle(func(context.Context, h.Input[h.NoPath, h.NoQuery, h.NoBody]) (string, error) { return "file", nil })
}
