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

func invalid(ex database.Executor, transport h.OptionalAuthenticationEndpoint[h.NoPath, h.NoQuery, h.NoBody, a.Member, h.NoContent]) {
	resolver := modelbinding.ByKey(ex, orm.Keyed(a.Others.Query(), a.Others.Key()), func(h.NoPath) model.ID[a.Other] { return model.ID[a.Other]{} })
	binding := h.ForOptionalBinding(transport)
	_ = modelbinding.BindAuthenticated(binding, resolver).Handle(func(context.Context, a.Member, modelbinding.Input[h.NoPath, h.NoQuery, h.NoBody, a.Other]) (h.NoContent, error) {
		return h.NoContent{}, nil
	})
}
