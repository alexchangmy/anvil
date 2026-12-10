package invalid

import (
	"context"

	a "anvil.test/goway/models/identity"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	h "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/modelbinding"
	"github.com/alexchangmy/anvil/model"
)

func invalid(ex database.Executor, transport h.Endpoint[h.NoPath, h.NoQuery, h.NoBody, h.NoContent]) {
	resolver := modelbinding.ByKey(ex, orm.Keyed(a.Members.Query(), a.Members.Key()), func(h.NoPath) model.ID[a.Member] { return model.ID[a.Member]{} })
	binding := h.ForBinding(transport)
	_ = modelbinding.Bind(binding, resolver).Handle(func(context.Context, modelbinding.Input[h.NoPath, h.NoQuery, h.NoBody, a.Other]) (h.NoContent, error) {
		return h.NoContent{}, nil
	})
}
