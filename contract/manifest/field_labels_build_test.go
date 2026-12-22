package manifest_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/alexchangmy/anvil/contract"
	"github.com/alexchangmy/anvil/contract/manifest"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/internal/diagnostic"
	"github.com/alexchangmy/anvil/validation"
)

func labelledBodySources(t *testing.T, labelled bool) manifest.Sources {
	t.Helper()
	field := validation.DefineField("name", func(body string) string { return body })
	if labelled {
		field = validation.WithLabelKey(field, "fields.name")
	}
	endpoint := anvilhttp.ValidateBody(
		anvilhttp.DefineEndpoint(anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "admins.create", Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath("/admins")), anvilhttp.EmptyQuery(), anvilhttp.JSONBody(contract.StringJSON[string]()), anvilhttp.JSONResponse(201, contract.StringJSON[string]())),
		validation.Rules(field, validation.NonBlank[string]()))
	router, err := anvilhttp.NewRouter(endpoint.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, string]) (string, error) {
		t.Fatal("metadata invoked handler")
		return "", nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	return manifest.Sources{HTTP: router, Catalog: englishCatalogue(t, "fields.name")}
}

func TestRequireFieldLabelsIsOptInAndKeepsManifestBytes(t *testing.T) {
	unlabeled := labelledBodySources(t, false)
	if _, err := manifest.Build(t.Context(), unlabeled); err != nil {
		t.Fatal(err)
	}
	unlabeled.RequireFieldLabels = true
	built, err := manifest.Build(t.Context(), unlabeled)
	findings, other := diagnostic.Findings(err)
	if built != nil || len(findings) != 1 || len(other) != 0 || findings[0].Subject != "route admins.create body field /name" {
		t.Fatal(findings, other, err)
	}

	sources := labelledBodySources(t, true)
	var exported [][]byte
	for _, required := range []bool{false, true} {
		sources.RequireFieldLabels = required
		built, err := manifest.Build(t.Context(), sources)
		if err != nil {
			t.Fatal(err)
		}
		data, err := built.JSON()
		if err != nil {
			t.Fatal(err)
		}
		exported = append(exported, data)
	}
	if !bytes.Equal(exported[0], exported[1]) {
		t.Fatal("the option changed the manifest")
	}
}
