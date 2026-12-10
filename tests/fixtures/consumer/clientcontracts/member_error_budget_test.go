package clientcontracts_test

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"anvil.test/consumer/clientcontracts"
	"github.com/alexchangmy/anvil/attribution"
	"github.com/alexchangmy/anvil/contract"
	"github.com/alexchangmy/anvil/contract/manifest"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/typescript"
	"github.com/alexchangmy/anvil/value"
)

type BudgetChoice struct {
	Kind  string `json:"kind"`
	Label string `json:"label"`
}

type UnionBudgetDetails struct {
	Choice BudgetChoice `json:"choice"`
}

type CollectionBudgetDetails struct {
	Choice BudgetChoice            `json:"choice"`
	Array  []BudgetChoice          `json:"array"`
	Map    map[string]BudgetChoice `json:"map"`
	Note   value.Optional[string]  `json:"note,omitzero"`
}

// The native gate compiles each client from exactly its server's limits. These
// are per-test contracts, independent of the published cohort.
func memberErrorBudgetClients(t *testing.T, dir string) http.Handler {
	t.Helper()
	const unionRoot = "anvil.test/consumer/clientcontracts_test.UnionBudgetDetails"
	const collectionRoot = "anvil.test/consumer/clientcontracts_test.CollectionBudgetDetails"
	types := []contract.Type{
		{ID: "budget.Choice", Kind: contract.UnionKind, Discriminator: "kind", Variants: []contract.Variant{{Tag: "existing", Type: "budget.Payload"}}},
		{ID: "budget.Payload", Kind: contract.ObjectKind, Properties: []contract.Property{{Name: "label", Type: "string", Required: true}}},
		{ID: "budget.Array", Kind: contract.ArrayKind, Element: "budget.Choice"},
		contract.JSONMapType[map[string]BudgetChoice]("budget.Map", "budget.Choice", "string", contract.StringJSONKey[string]()),
		{ID: "string", Kind: contract.StringKind},
	}
	choice := contract.Property{Name: "choice", Type: "budget.Choice", Required: true}
	union := anvilhttp.DefineErrorDetails("union_budget", 409, "Conflict", contract.DefineJSON[UnionBudgetDetails](contract.Schema{Root: unionRoot, Types: append(append([]contract.Type(nil), types...), contract.Type{ID: unionRoot, Kind: contract.ObjectKind, Properties: []contract.Property{choice}})}))
	collection := anvilhttp.DefineErrorDetails("collection_budget", 409, "Conflict", contract.DefineJSON[CollectionBudgetDetails](contract.Schema{Root: collectionRoot, Types: append(append([]contract.Type(nil), types...), contract.Type{ID: collectionRoot, Kind: contract.ObjectKind, Properties: []contract.Property{
		choice, {Name: "array", Type: "budget.Array", Required: true}, {Name: "map", Type: "budget.Map", Required: true}, {Name: "note", Type: "string"},
	}})}))
	payload := CollectionBudgetDetails{Choice: BudgetChoice{Kind: "existing", Label: "x"}, Array: []BudgetChoice{{Kind: "existing", Label: "a"}}, Map: map[string]BudgetChoice{"first": {Kind: "existing", Label: "m"}}}
	handlers := make(map[string]http.Handler)
	for steps := 15; steps <= 48; steps++ {
		limits := anvilhttp.DefaultEndpointLimits()
		limits.Response.Steps = steps
		endpoint := anvilhttp.ConfigureEndpoint(clientcontracts.MemberCreate, anvilhttp.Limits(limits))
		private := func(id anvilhttp.RouteID, path string, declaration anvilhttp.ErrorDeclarationOption, failure error) anvilhttp.RouteRegistration {
			idRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: id, Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath(path))
			endpoint := anvilhttp.DefineEndpoint(idRoute, anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204), anvilhttp.Errors(declaration))

			return anvilhttp.ConfigureEndpoint(endpoint, anvilhttp.Limits(limits)).Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (anvilhttp.NoContent, error) {
				return anvilhttp.NoContent{}, failure
			})
		}
		optional := payload
		optional.Note = value.Set("note")
		router, err := anvilhttp.NewRouter(endpoint.Handle(clientcontracts.HandleMemberCreate),
			private("budget.union", "/union", union, union.New(UnionBudgetDetails{Choice: payload.Choice})),
			private("budget.collections", "/collections", collection, collection.New(payload)),
			private("budget.optional", "/optional", collection, collection.New(optional)),
		)
		if err != nil {
			t.Fatal(steps, err)
		}
		source, err := manifest.Build(t.Context(), manifest.Sources{HTTP: router})
		if err != nil {
			t.Fatal(err)
		}
		output, err := typescript.Render(source)
		if err != nil {
			t.Fatal(err)
		}
		name := strconv.Itoa(steps)
		if err := os.WriteFile(filepath.Join(dir, "steps-"+name+".ts"), output, 0600); err != nil {
			t.Fatal(err)
		}
		handlers[name] = router
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler := handlers[r.Header.Get("X-Fixture-Steps")]
		if handler == nil {
			http.NotFound(w, r)
			return
		}
		if r.URL.Path != "/members" {
			handler.ServeHTTP(w, r)
			return
		}
		origin, err := (attribution.Origin{}).WithRequest(attribution.Request{ID: "11111111-1111-4111-8111-111111111111"})
		if err != nil {
			t.Error(err)
			http.Error(w, "request metadata", 500)
			return
		}
		ctx, err := attribution.WithContext(r.Context(), origin)
		if err != nil {
			t.Error(err)
			http.Error(w, "request metadata", 500)
			return
		}
		handler.ServeHTTP(w, r.WithContext(ctx))
	})
}

func TestMemberErrorResponseDepthFloor(t *testing.T) {
	for _, depth := range []int{2, 3} {
		limits := anvilhttp.DefaultEndpointLimits()
		limits.Response.Depth = depth
		endpoint := anvilhttp.ConfigureEndpoint(clientcontracts.MemberCreate, anvilhttp.Limits(limits))
		err := anvilhttp.ValidateEndpoint(endpoint)
		if (err == nil) != (depth == 3) {
			t.Fatal("required nested details depth", depth, err)
		}
	}
}
