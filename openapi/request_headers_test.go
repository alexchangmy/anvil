package openapi_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/alexchangmy/anvil/contract"
	"github.com/alexchangmy/anvil/contract/manifest"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/openapi"
	"github.com/alexchangmy/anvil/value"
)

func TestOpenAPIRequestHeaders(t *testing.T) {
	type input struct {
		Version  string
		Sequence value.Optional[int64]
	}
	endpoint := anvilhttp.DefineEndpoint(anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "headers", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/headers")), anvilhttp.DefineQuery(
		anvilhttp.HeaderParam("x-app-version", anvilhttp.StringQuery[string](), func(q *input) *string { return &q.Version }).WithPresentation(contract.Presentation{Kind: contract.TextPresentation, LabelKey: "fields.version"}),
		anvilhttp.OptionalHeaderParam("x-sequence", anvilhttp.IntegerQuery[int64](), func(q *input) *value.Optional[int64] { return &q.Sequence }),
	), anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204))
	router, err := anvilhttp.NewRouter(endpoint.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, input, anvilhttp.NoBody]) (anvilhttp.NoContent, error) {
		return anvilhttp.NoContent{}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	source, err := manifest.Build(t.Context(), manifest.Sources{HTTP: router, Catalog: englishCatalogue(t, "fields.version")})
	if err != nil {
		t.Fatal(err)
	}
	data, err := openapi.Render(source, openapi.Options{Title: "Headers", APIVersion: "1"})
	if err != nil {
		t.Fatal(err)
	}
	var document struct {
		Paths map[string]map[string]struct {
			Parameters []struct {
				Name     string         `json:"name"`
				In       string         `json:"in"`
				Required bool           `json:"required"`
				Style    string         `json:"style"`
				Explode  *bool          `json:"explode"`
				Schema   map[string]any `json:"schema"`
			} `json:"parameters"`
		} `json:"paths"`
	}
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	parameters := document.Paths["/headers"]["get"].Parameters
	if len(parameters) != 2 {
		t.Fatal(parameters)
	}
	for i, parameter := range parameters {
		if parameter.In != "header" || parameter.Style != "simple" || parameter.Explode == nil || *parameter.Explode || parameter.Required != (i == 0) || parameter.Schema["$ref"] == nil || parameter.Schema["type"] == "array" {
			t.Fatal(parameter)
		}
	}
	if parameters[0].Name != "X-App-Version" || parameters[1].Name != "X-Sequence" {
		t.Fatal(parameters)
	}
}
