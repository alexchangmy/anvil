package endpoint_authenticated

import (
	"context"
	stdhttp "net/http"
	"time"

	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/contract"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/validation"
)

type Actor struct {
	ID   string
	Name string
}

type ItemPath struct {
	ID string
}

func itemPathDescriptor() anvilhttp.Path[ItemPath] {
	return anvilhttp.DefinePath("/items/{id}",
		anvilhttp.Param("id", anvilhttp.StringPath[string](), func(p *ItemPath) *string { return &p.ID }),
	)
}

type ItemQuery struct {
	Search string `query:"search"`
}

func itemQueryDescriptor() anvilhttp.Query[ItemQuery] {
	return anvilhttp.DefineQuery(
		anvilhttp.QueryParam("search", anvilhttp.StringQuery[string](), func(q *ItemQuery) *string { return &q.Search }),
	)
}

type ItemBody struct {
	Name string `json:"name"`
}

func itemBodyJSON() contract.JSON[ItemBody] {
	return contract.DefineJSON[ItemBody](contract.Schema{
		Root: "anvil.test/consumer/testdata/footprint/endpoint_authenticated.ItemBody",
		Types: []contract.Type{
			{
				ID:   "anvil.test/consumer/testdata/footprint/endpoint_authenticated.ItemBody",
				Kind: contract.ObjectKind,
				Properties: []contract.Property{
					{Name: "name", Type: "string", Required: true},
				},
			},
			{ID: "string", Kind: contract.StringKind},
		},
	})
}

func itemBodyRules() validation.Rule[ItemBody] {
	nameField := validation.DefineField("name", func(v ItemBody) string { return v.Name })
	return validation.All(validation.Rules(nameField, validation.MinLength[string](1)))
}

type ItemReply struct {
	Message string `json:"message"`
}

func itemReplyJSON() contract.JSON[ItemReply] {
	return contract.DefineJSON[ItemReply](contract.Schema{
		Root: "anvil.test/consumer/testdata/footprint/endpoint_authenticated.ItemReply",
		Types: []contract.Type{
			{
				ID:   "anvil.test/consumer/testdata/footprint/endpoint_authenticated.ItemReply",
				Kind: contract.ObjectKind,
				Properties: []contract.Property{
					{Name: "message", Type: "string", Required: true},
				},
			},
			{ID: "string", Kind: contract.StringKind},
		},
	})
}

var (
	auditMiddleware = anvilhttp.DefineMiddleware("probe.audit", func(next stdhttp.Handler) (stdhttp.Handler, error) {
		return next, nil
	})
	deniedError = anvilhttp.DefineError("probe.denied", 409, "Probe conflict")
)

func Route(binding anvilhttp.GuardBinding[Actor], scopes auth.AccessScopes[Actor], permission auth.Permission[Actor]) anvilhttp.RouteRegistration {
	scope := anvilhttp.DefineScope("/v1", "probe")
	route := anvilhttp.DefineRoute(
		anvilhttp.RouteSpec{
			ID:     "items.guarded",
			Method: anvilhttp.POST,
			Access: anvilhttp.Guarded,
		},
		itemPathDescriptor(),
	)
	endpoint := anvilhttp.DefineEndpoint(
		route,
		itemQueryDescriptor(),
		anvilhttp.JSONBody(itemBodyJSON()),
		anvilhttp.JSONResponse(200, itemReplyJSON()),
		anvilhttp.Within(scope),
		anvilhttp.Timeout(5*time.Second),
		anvilhttp.Errors(deniedError),
		anvilhttp.Use(auditMiddleware),
	)
	validated := anvilhttp.ValidateBody(endpoint, itemBodyRules())
	secured := anvilhttp.Authenticated(validated, binding, anvilhttp.AllOf(anvilhttp.Scopes(scopes), anvilhttp.Permissions(permission)))
	return secured.Handle(func(_ context.Context, _ Actor, in anvilhttp.Input[ItemPath, ItemQuery, ItemBody]) (ItemReply, error) {
		return ItemReply{Message: in.Body.Name}, nil
	})
}
