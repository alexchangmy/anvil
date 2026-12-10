package modelbinding_test

import (
	"context"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/alexchangmy/anvil/contract"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/modelbinding"
	"github.com/alexchangmy/anvil/validation"
	"github.com/alexchangmy/anvil/value"
)

type Rename struct {
	Name string `json:"name"`
}
type renameInput = modelbinding.Input[path, anvilhttp.NoQuery, Rename, member]

func renameEndpoint() anvilhttp.Endpoint[path, anvilhttp.NoQuery, Rename, anvilhttp.NoContent] {
	root := contract.TypeID(reflect.TypeFor[Rename]().PkgPath() + ".Rename")
	body := contract.DefineJSON[Rename](contract.Schema{Root: root, Types: []contract.Type{
		{ID: root, Kind: contract.ObjectKind, Properties: []contract.Property{{Name: "name", Type: "string", Required: true}}},
		{ID: "string", Kind: contract.StringKind},
	}})
	return anvilhttp.ValidateBody(anvilhttp.DefineEndpoint(
		anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "members.rename", Method: anvilhttp.PATCH, Access: anvilhttp.Public},
			anvilhttp.DefinePath("/members/{member}", anvilhttp.Param("member", anvilhttp.IntegerPath[memberKey](), func(p *path) *memberKey { return &p.Member }))),
		anvilhttp.EmptyQuery(), anvilhttp.JSONBody(body), anvilhttp.EmptyResponse(204),
	), validation.Rules(validation.DefineField("name", func(b Rename) string { return b.Name }), validation.NonBlank[string]()))
}

// A missing bound model is 404 and a resource denial 403 before body
// validation can report 422; the handler receives the model from the single
// lookup performed by the binding stage.
func TestBindingStageResolvesBeforeBodyValidation(t *testing.T) {
	var lookups, handled atomic.Int32
	resolver := modelbinding.Define(func(_ context.Context, p path) (value.Optional[member], error) {
		lookups.Add(1)
		if p.Member == 404 {
			return value.Optional[member]{}, nil
		}
		return value.Set(member{ID: p.Member}), nil
	})
	bound := modelbinding.AuthorizeResource(modelbinding.Bind(anvilhttp.ForBinding(renameEndpoint()), resolver), func(_ context.Context, in renameInput) error {
		if in.Model.ID == 403 {
			return anvilhttp.Forbidden
		}
		return nil
	})
	r := router(t, bound.Handle(func(_ context.Context, in renameInput) (anvilhttp.NoContent, error) {
		handled.Add(1)
		if in.Model.ID != 42 || in.Request.Body.Name != "Jane" {
			t.Error("handler lost the bound model or request")
		}
		return anvilhttp.NoContent{}, nil
	}))
	for _, tc := range []struct {
		member, body string
		status       int
	}{{"404", `{"name":" "}`, 404}, {"403", `{"name":" "}`, 403}, {"42", `{"name":" "}`, 422}, {"42", `{"name":"Jane"}`, 204}} {
		before := lookups.Load()
		request := httptest.NewRequest("PATCH", "/members/"+tc.member, strings.NewReader(tc.body))
		request.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, request)
		if w.Code != tc.status || lookups.Load()-before != 1 {
			t.Fatalf("%s %s: %d after %d lookups %s", tc.member, tc.body, w.Code, lookups.Load()-before, w.Body.String())
		}
	}
	if handled.Load() != 1 {
		t.Fatal("handler count", handled.Load())
	}
}

// customTransport lacks the binding capability; resolution keeps its
// explicit handler position after validation.
type customTransport struct {
	anvilhttp.Endpoint[path, anvilhttp.NoQuery, Rename, anvilhttp.NoContent]
}

func (c customTransport) Handle(handler anvilhttp.Handler[path, anvilhttp.NoQuery, Rename, anvilhttp.NoContent]) anvilhttp.RouteRegistration {
	return c.Endpoint.Handle(handler)
}
func (c customTransport) Validate() error { return anvilhttp.ValidateEndpoint(c.Endpoint) }
func (c customTransport) Description() (anvilhttp.EndpointInfo, error) {
	return anvilhttp.InspectEndpoint(c.Endpoint)
}

func TestExplicitBindingAfterValidation(t *testing.T) {
	var lookups atomic.Int32
	resolver := modelbinding.Define(func(context.Context, path) (value.Optional[member], error) {
		lookups.Add(1)
		return value.Optional[member]{}, nil
	})
	r := router(t, modelbinding.Bind[path, anvilhttp.NoQuery, Rename, member, anvilhttp.NoContent](anvilhttp.AfterValidation(customTransport{renameEndpoint()}), resolver).Handle(func(context.Context, renameInput) (anvilhttp.NoContent, error) {
		return anvilhttp.NoContent{}, nil
	}))
	request := httptest.NewRequest("PATCH", "/members/404", strings.NewReader(`{"name":" "}`))
	request.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, request)
	if w.Code != 422 || lookups.Load() != 0 {
		t.Fatal("custom transport fallback", w.Code, lookups.Load())
	}
}
