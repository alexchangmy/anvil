package openapi_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/alexchangmy/anvil/contract"
	"github.com/alexchangmy/anvil/contract/manifest"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/openapi"
)

type noInput = anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]

func TestOpenAPIDescribesStatusesRedirectsAndRawBodies(t *testing.T) {
	route := func(id anvilhttp.RouteID, method anvilhttp.Method, path string) anvilhttp.Route[anvilhttp.NoPath] {
		return anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: id, Method: method, Access: anvilhttp.Public}, anvilhttp.StaticPath(path))
	}
	upsert := anvilhttp.DefineEndpoint(route("items.upsert", anvilhttp.PUT, "/upsert"), anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.JSONResponses(contract.StringJSON[string](), 200, 201))
	moved := anvilhttp.DefineEndpoint(route("session.continue", anvilhttp.POST, "/continue"), anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.RedirectResponse(303))
	events := anvilhttp.DefineEndpoint(route("items.events", anvilhttp.GET, "/events"), anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.EventStreamResponse(contract.StringJSON[string]()))
	raw := anvilhttp.DefineEndpoint(route("files.raw", anvilhttp.POST, "/raw"), anvilhttp.EmptyQuery(), anvilhttp.RawRequestBody("application/octet-stream", "image/png"), anvilhttp.JSONResponse(201, contract.StringJSON[string]()))
	router, err := anvilhttp.NewRouter(
		upsert.Handle(func(context.Context, noInput) (anvilhttp.Statused[string], error) {
			return anvilhttp.Statused[string]{}, nil
		}),
		moved.Handle(func(context.Context, noInput) (anvilhttp.Redirect, error) { return anvilhttp.RedirectTo("/"), nil }),
		events.Handle(func(context.Context, noInput) (anvilhttp.Events[string], error) {
			return anvilhttp.EventsFrom(func(context.Context, *anvilhttp.EventSink[string]) error { return nil }), nil
		}),
		raw.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.RawBody]) (string, error) {
			return "", nil
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	source, err := manifest.Build(t.Context(), manifest.Sources{HTTP: router})
	if err != nil {
		t.Fatal(err)
	}
	data, err := openapi.Render(source, openapi.Options{Title: "Consumer API", APIVersion: "1"})
	if err != nil {
		t.Fatal(err)
	}
	type media struct {
		Schema map[string]any `json:"schema"`
	}
	type response struct {
		Content map[string]media          `json:"content"`
		Headers map[string]map[string]any `json:"headers"`
	}
	type operation struct {
		RequestBody *struct {
			Content map[string]media `json:"content"`
		} `json:"requestBody"`
		Responses map[string]response `json:"responses"`
	}
	var document struct {
		Paths map[string]map[string]operation `json:"paths"`
	}
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	upserted := document.Paths["/upsert"]["put"].Responses
	if upserted["200"].Content["application/json"].Schema == nil || upserted["201"].Content["application/json"].Schema == nil {
		t.Fatal("alternative statuses", upserted)
	}
	redirect := document.Paths["/continue"]["post"].Responses["303"]
	if redirect.Content != nil || redirect.Headers["Location"]["required"] != true {
		t.Fatal("redirect", redirect)
	}
	stream := document.Paths["/events"]["get"].Responses["200"].Content[anvilhttp.EventStreamMediaType]
	if stream.Schema["type"] != "string" || !strings.Contains(string(data), `"x-anvil-event-data"`) {
		t.Fatal("event stream", stream)
	}
	body := document.Paths["/raw"]["post"].RequestBody
	if body == nil || body.Content["application/octet-stream"].Schema["format"] != "binary" || body.Content["image/png"].Schema["format"] != "binary" {
		t.Fatal("raw body", body)
	}
}
