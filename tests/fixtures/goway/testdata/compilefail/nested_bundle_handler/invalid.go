package invalid

import (
	"context"

	"anvil.test/goway/models"
	h "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/modelbinding"
)

func bad(endpoint h.Endpoint[h.NoPath, h.NoQuery, h.NoBody, h.NoContent], resolver modelbinding.Resolver[h.NoPath, modelbinding.Models[models.User, models.Order]]) {
	binding := h.ForBinding(endpoint)
	_ = modelbinding.Bind(binding, resolver).Handle(func(context.Context, modelbinding.Input[h.NoPath, h.NoQuery, h.NoBody, models.User]) (h.NoContent, error) {
		return h.NoContent{}, nil
	})
}
