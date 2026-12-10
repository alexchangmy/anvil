package openapi_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/alexchangmy/anvil/contract"
	"github.com/alexchangmy/anvil/contract/manifest"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/openapi"
)

// Hints reach every transport input, and a repeated input's hint describes
// each element, as in the manifest.
func TestOpenAPIPresentsURLFormAndMultipartInputs(t *testing.T) {
	type Path struct{ Slug string }
	type Search struct{ Sites []string }
	type Login struct{ Secret string }
	type Upload struct {
		Note  string
		Photo anvilhttp.UploadedFile
	}
	route := func(id anvilhttp.RouteID, method anvilhttp.Method, pattern string) anvilhttp.Route[anvilhttp.NoPath] {
		return anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: id, Method: method, Access: anvilhttp.Public}, anvilhttp.StaticPath(pattern))
	}
	text := contract.Presentation{Kind: contract.TextPresentation, LabelKey: "fields.slug"}
	show := anvilhttp.DefineEndpoint(
		anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "items.show", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.DefinePath("/items/{slug}", anvilhttp.Param("slug", anvilhttp.StringPath[string](), func(p *Path) *string { return &p.Slug }).WithPresentation(text))),
		anvilhttp.DefineQuery(anvilhttp.RepeatedQueryParam("site", anvilhttp.StringQuery[string](), func(q *Search) *[]string { return &q.Sites }).WithPresentation(contract.Presentation{Kind: contract.URLPresentation})),
		anvilhttp.EmptyBody(), anvilhttp.JSONResponse(200, contract.StringJSON[string]()))
	login := anvilhttp.DefineEndpoint(route("session.create", anvilhttp.POST, "/session"), anvilhttp.EmptyQuery(),
		anvilhttp.FormBody(anvilhttp.DefineQuery(anvilhttp.QueryParam("secret", anvilhttp.StringQuery[string](), func(l *Login) *string { return &l.Secret }).WithPresentation(contract.Presentation{Kind: contract.PasswordPresentation}))),
		anvilhttp.JSONResponse(200, contract.StringJSON[string]()))
	upload := anvilhttp.DefineEndpoint(route("uploads.create", anvilhttp.POST, "/uploads"), anvilhttp.EmptyQuery(),
		anvilhttp.MultipartBody(anvilhttp.DefineMultipart(
			anvilhttp.TextPart(anvilhttp.QueryParam("note", anvilhttp.StringQuery[string](), func(u *Upload) *string { return &u.Note })).WithPresentation(contract.Presentation{Kind: contract.MultilinePresentation}),
			anvilhttp.FilePart("photo", func(u *Upload) *anvilhttp.UploadedFile { return &u.Photo }).WithPresentation(contract.Presentation{Kind: contract.FilePresentation}),
		)),
		anvilhttp.JSONResponse(201, contract.StringJSON[string]()))
	router, err := anvilhttp.NewRouter(
		show.Handle(func(context.Context, anvilhttp.Input[Path, Search, anvilhttp.NoBody]) (string, error) {
			return "", nil
		}),
		login.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, Login]) (string, error) {
			return "", nil
		}),
		upload.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, Upload]) (string, error) {
			return "", nil
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	source, err := manifest.Build(t.Context(), manifest.Sources{HTTP: router, Catalog: englishCatalogue(t, "fields.slug")})
	if err != nil {
		t.Fatal(err)
	}
	data, err := openapi.Render(source, openapi.Options{Title: "Presentation", APIVersion: "1"})
	if err != nil {
		t.Fatal(err)
	}
	var document map[string]any
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	at := func(value any, keys ...string) map[string]any {
		t.Helper()
		for _, key := range keys {
			object, ok := value.(map[string]any)
			if !ok {
				t.Fatalf("missing %s", key)
			}
			value = object[key]
		}
		object, ok := value.(map[string]any)
		if !ok {
			t.Fatalf("missing %v", keys)
		}
		return object
	}
	kind := func(schema map[string]any) any {
		hint, _ := schema["x-anvil-presentation"].(map[string]any)
		return hint["kind"]
	}
	parameters := map[string]map[string]any{}
	for _, raw := range at(document, "paths", "/items/{slug}", "get")["parameters"].([]any) {
		parameter := raw.(map[string]any)
		parameters[parameter["name"].(string)] = parameter["schema"].(map[string]any)
	}
	if kind(parameters["slug"]) != "text" {
		t.Fatal("path parameter presentation missing", parameters["slug"])
	}
	if site := parameters["site"]; site["type"] != "array" || site["x-anvil-presentation"] != nil || kind(at(site, "items")) != "url" {
		t.Fatal("repeated query presentation must describe each element", site)
	}
	secret := at(document, "paths", "/session", "post", "requestBody", "content", "application/x-www-form-urlencoded", "schema", "properties", "secret")
	if kind(secret) != "password" || secret["writeOnly"] != true {
		t.Fatal("form field presentation missing", secret)
	}
	parts := at(document, "paths", "/uploads", "post", "requestBody", "content", "multipart/form-data", "schema", "properties")
	if kind(at(parts, "note")) != "multiline" || kind(at(parts, "photo")) != "file" {
		t.Fatal("multipart presentation missing", parts)
	}
}
