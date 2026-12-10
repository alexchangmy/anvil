package manifest_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/alexchangmy/anvil/contract"
	"github.com/alexchangmy/anvil/contract/manifest"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

type noInput = anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]

// transportKinds registers one endpoint per newer response/body contract.
func transportKinds(t *testing.T) *manifest.Manifest {
	t.Helper()
	route := func(id anvilhttp.RouteID, method anvilhttp.Method, path string) anvilhttp.Route[anvilhttp.NoPath] {
		return anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: id, Method: method, Access: anvilhttp.Public}, anvilhttp.StaticPath(path))
	}
	upsert := anvilhttp.DefineEndpoint(route("items.upsert", anvilhttp.PUT, "/upsert"), anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.JSONResponses(contract.StringJSON[string](), 200, 201))
	moved := anvilhttp.DefineEndpoint(route("session.continue", anvilhttp.POST, "/continue"), anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.RedirectResponse(303))
	events := anvilhttp.DefineEndpoint(route("items.events", anvilhttp.GET, "/events"), anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.EventStreamResponse(contract.StringJSON[string]()))
	raw := anvilhttp.DefineEndpoint(route("files.raw", anvilhttp.POST, "/raw"), anvilhttp.EmptyQuery(), anvilhttp.RawRequestBody("application/octet-stream"), anvilhttp.JSONResponse(201, contract.StringJSON[string]()))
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
	return source
}

func TestManifestDescribesStatusesRedirectsAndRawBodies(t *testing.T) {
	document, err := transportKinds(t).Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	operations := make(map[string]manifest.Operation)
	for _, op := range document.HTTP {
		operations[op.Name] = op
	}
	if op := operations["itemsUpsert"]; op.Status != 200 || len(op.Statuses) != 2 || op.Statuses[1] != 201 || op.Response == nil {
		t.Fatal("alternative statuses", op)
	}
	if op := operations["sessionContinue"]; !op.Redirect || op.Status != 303 || op.Response != nil {
		t.Fatal("redirect", op)
	}
	if op := operations["itemsEvents"]; op.Response == nil || op.Response.MediaType != anvilhttp.EventStreamMediaType || op.Response.Type != "string" {
		t.Fatal("event stream", op.Response)
	}
	if op := operations["filesRaw"]; op.Body == nil || op.Body.Raw == nil || op.Body.MediaType != "application/octet-stream" || op.Body.Type != "" || op.Limits.Raw.Bytes <= 0 {
		t.Fatal("raw body", op.Body)
	}
	type mutation struct {
		operation string
		change    func(*manifest.Operation)
	}
	for name, tc := range map[string]mutation{
		"redirect-2xx": {"sessionContinue", func(op *manifest.Operation) { op.Status = 200 }},
		"redirect-with-body": {"sessionContinue", func(op *manifest.Operation) {
			op.Response = &manifest.Payload{MediaType: "application/json", Type: "string"}
		}},
		"redirect-statuses":      {"sessionContinue", func(op *manifest.Operation) { op.Statuses = []int{303, 307} }},
		"status-3xx":             {"sessionContinue", func(op *manifest.Operation) { op.Redirect = false }},
		"statuses-order":         {"itemsUpsert", func(op *manifest.Operation) { op.Statuses = []int{201, 200} }},
		"statuses-bodyless":      {"itemsUpsert", func(op *manifest.Operation) { op.Statuses = []int{200, 204} }},
		"statuses-without-json":  {"itemsUpsert", func(op *manifest.Operation) { op.Response = nil }},
		"raw-with-type":          {"filesRaw", func(op *manifest.Operation) { op.Body.Type = "string" }},
		"raw-without-limit":      {"filesRaw", func(op *manifest.Operation) { op.Limits.Raw.Bytes = 0 }},
		"raw-media-disagreement": {"filesRaw", func(op *manifest.Operation) { op.Body.MediaType = "text/plain" }},
		"events-request": {"filesRaw", func(op *manifest.Operation) {
			op.Body = &manifest.Payload{MediaType: anvilhttp.EventStreamMediaType, Type: "string"}
		}},
		"events-without-type": {"itemsEvents", func(op *manifest.Operation) { op.Response.Type = "" }},
		"raw-response":        {"filesRaw", func(op *manifest.Operation) { op.Response = &manifest.Payload{Raw: op.Body.Raw} }},
	} {
		t.Run(name, func(t *testing.T) {
			changed, err := transportKinds(t).Snapshot()
			if err != nil {
				t.Fatal(err)
			}
			for i := range changed.HTTP {
				if changed.HTTP[i].Name == tc.operation {
					tc.change(&changed.HTTP[i])
				}
			}
			data, err := json.Marshal(changed)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := manifest.Decode(data); err == nil {
				t.Fatal("invalid transport contract accepted")
			}
		})
	}
}
