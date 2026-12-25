package http_test

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/alexchangmy/anvil/contract"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

func TestTransportPresentationUsesActualCodec(t *testing.T) {
	type Input struct {
		Name  string
		Count int
		File  anvilhttp.UploadedFile
	}
	text := anvilhttp.QueryParam("name", anvilhttp.StringQuery[string](), func(i *Input) *string { return &i.Name })
	hint := contract.Presentation{Kind: contract.EmailPresentation, LabelKey: "fields.email"}
	query := anvilhttp.DefineQuery(text.WithPresentation(hint))
	fields, err := anvilhttp.QueryParameters(query)
	if err != nil || fields[0].Presentation != hint {
		t.Fatal(fields, err)
	}
	fields[0].Presentation.Kind = contract.FilePresentation
	fields, err = anvilhttp.QueryParameters(query)
	if err != nil || fields[0].Presentation != hint {
		t.Fatal("metadata alias", err)
	}
	if anvilhttp.ValidateQueryDescriptor(anvilhttp.DefineQuery(text.WithPresentation(contract.Presentation{Kind: contract.MoneyPresentation}))) == nil {
		t.Fatal("money on plain text accepted")
	}
	path := anvilhttp.DefinePath("/{name}", anvilhttp.Param("name", anvilhttp.StringPath[string](), func(i *Input) *string { return &i.Name }).WithPresentation(hint))
	paths, err := anvilhttp.PathParameters(path)
	if err != nil || paths[0].Presentation != hint {
		t.Fatal(paths, err)
	}
	badPath := anvilhttp.DefinePath("/{count}", anvilhttp.Param("count", anvilhttp.IntegerPath[int](), func(i *Input) *int { return &i.Count }).WithPresentation(hint))
	if _, err := anvilhttp.PathParameters(badPath); err == nil {
		t.Fatal("email on integer path accepted")
	}
	file := anvilhttp.FilePart("file", func(i *Input) *anvilhttp.UploadedFile { return &i.File })
	parts := anvilhttp.DefineMultipart(anvilhttp.TextPart(text).WithPresentation(hint), file.WithPresentation(contract.Presentation{Kind: contract.FilePresentation}))
	description, err := anvilhttp.InspectMultipart(parts)
	if err != nil || len(description.Parts) != 2 {
		t.Fatal(description, err)
	}
	if err := anvilhttp.ValidateMultipart(anvilhttp.DefineMultipart(file.WithPresentation(hint))); err == nil || !strings.Contains(err.Error(), `"file"`) {
		t.Fatal("email file accepted or not named", err)
	}
	type Parts struct{ Count int }
	meta := anvilhttp.JSONPart("meta", contract.IntegerJSON[int](), func(p *Parts) *int { return &p.Count })
	if err := anvilhttp.ValidateMultipart(anvilhttp.DefineMultipart(meta.WithPresentation(contract.Presentation{Kind: contract.TextPresentation}))); err == nil || !strings.Contains(err.Error(), `"meta"`) {
		t.Fatal("contradictory JSON part accepted or not named", err)
	}
}

func TestRequestHeaderPasswordPresentationRegisters(t *testing.T) {
	type Input struct{ Token string }
	password := contract.Presentation{Kind: contract.PasswordPresentation}
	fields := anvilhttp.DefineQuery(anvilhttp.HeaderParam("X-Token", anvilhttp.StringQuery[string](), func(i *Input) *string { return &i.Token }).WithPresentation(password))
	route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "headers.password", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/headers"))
	endpoint := anvilhttp.DefineEndpoint(route, fields, anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204))
	router, err := anvilhttp.NewRouter(endpoint.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, Input, anvilhttp.NoBody]) (anvilhttp.NoContent, error) {
		return anvilhttp.NoContent{}, nil
	}))
	if err != nil {
		t.Fatal("password header rejected", err)
	}
	if got := router.Endpoints()[0].Headers[0].Presentation; got != password {
		t.Fatalf("header presentation changed: %+v", got)
	}
}

func TestPresentationKeepsCredentialsOutOfURLsAndOutputs(t *testing.T) {
	type Input struct {
		Token string
		Count int
	}
	password := contract.Presentation{Kind: contract.PasswordPresentation}
	// Path segments are URL components; a password hint never describes one.
	path := anvilhttp.DefinePath("/{token}", anvilhttp.Param("token", anvilhttp.StringPath[string](), func(i *Input) *string { return &i.Token }).WithPresentation(password))
	if _, err := anvilhttp.PathParameters(path); err == nil {
		t.Fatal("password path parameter accepted")
	}
	route := func(id anvilhttp.RouteID, method anvilhttp.Method, pattern string) anvilhttp.Route[anvilhttp.NoPath] {
		return anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: id, Method: method, Access: anvilhttp.Public}, anvilhttp.StaticPath(pattern))
	}
	// One declaration is a URL query on one endpoint and a form body on another.
	fields := anvilhttp.DefineQuery(anvilhttp.QueryParam("token", anvilhttp.StringQuery[string](), func(i *Input) *string { return &i.Token }).WithPresentation(password))
	if anvilhttp.ValidateEndpoint(anvilhttp.DefineEndpoint(route("tokens.show", anvilhttp.GET, "/tokens"), fields, anvilhttp.EmptyBody(), anvilhttp.JSONResponse(200, contract.StringJSON[string]()))) == nil {
		t.Fatal("password query parameter accepted")
	}
	if err := anvilhttp.ValidateEndpoint(anvilhttp.DefineEndpoint(route("tokens.create", anvilhttp.POST, "/tokens"), anvilhttp.EmptyQuery(), anvilhttp.FormBody(fields), anvilhttp.JSONResponse(200, contract.StringJSON[string]()))); err != nil {
		t.Fatal("password form field rejected", err)
	}
	// Output graphs reaching a password hint fail registration, even with no
	// client export; the declaration itself remains a valid input DTO.
	type Secret struct {
		Password string `json:"password"`
	}
	id := contract.TypeID(reflect.TypeFor[Secret]().PkgPath() + ".Secret")
	secret := contract.DefineJSON[Secret](contract.Schema{Root: id, Types: []contract.Type{
		{ID: id, Kind: contract.ObjectKind, Properties: []contract.Property{{Name: "password", Type: "string", Required: true, Presentation: password}}},
		{ID: "string", Kind: contract.StringKind},
	}})
	type none = anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]
	echo := anvilhttp.DefineEndpoint(route("secrets.show", anvilhttp.GET, "/secret"), anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.JSONResponse(200, secret))
	if _, err := anvilhttp.NewRouter(echo.Handle(func(context.Context, none) (Secret, error) { return Secret{}, nil })); err == nil || !strings.HasPrefix(err.Error(), "GET /secret (secrets.show): ") {
		t.Fatal("password response registered, or its refusal does not name the route", err)
	}
	events := anvilhttp.DefineEndpoint(route("secrets.events", anvilhttp.GET, "/secrets"), anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.EventStreamResponse(secret))
	if _, err := anvilhttp.NewRouter(events.Handle(func(context.Context, none) (anvilhttp.Events[Secret], error) {
		return anvilhttp.EventsFrom(func(context.Context, *anvilhttp.EventSink[Secret]) error { return nil }), nil
	})); err == nil {
		t.Fatal("password event stream registered")
	}
	accepted := anvilhttp.DefineEndpoint(route("secrets.create", anvilhttp.POST, "/secrets"), anvilhttp.EmptyQuery(), anvilhttp.JSONBody(secret), anvilhttp.JSONResponse(201, contract.StringJSON[string]()))
	if _, err := anvilhttp.NewRouter(accepted.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, Secret]) (string, error) {
		return "", nil
	})); err != nil {
		t.Fatal("password request body rejected", err)
	}
	// Registration names a contradicting parameter.
	count := anvilhttp.DefineQuery(anvilhttp.QueryParam("count", anvilhttp.IntegerQuery[int](), func(i *Input) *int { return &i.Count }).WithPresentation(contract.Presentation{Kind: contract.EmailPresentation}))
	if err := anvilhttp.ValidateQueryDescriptor(count); err == nil || !strings.Contains(err.Error(), `"count"`) {
		t.Fatal("contradiction did not name its parameter", err)
	}
}
