package manifest_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"github.com/alexchangmy/anvil/contract"
	"github.com/alexchangmy/anvil/contract/manifest"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

type NonEmptyManifestSKU string

func (s NonEmptyManifestSKU) MarshalJSON() ([]byte, error) { return json.Marshal(string(s)) }
func (s *NonEmptyManifestSKU) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}
	*s = NonEmptyManifestSKU(text)
	return nil
}
func (NonEmptyManifestSKU) JSONContract() contract.JSON[NonEmptyManifestSKU] {
	typ := reflect.TypeFor[NonEmptyManifestSKU]()
	id := contract.TypeID(typ.PkgPath() + "." + typ.Name())
	return contract.DefineJSONValue[NonEmptyManifestSKU](contract.Schema{
		Root:  id,
		Types: []contract.Type{{ID: id, Kind: contract.StringKind, NonEmpty: true}},
	})
}

type NonEmptyManifestBody struct {
	SKU  NonEmptyManifestSKU `json:"sku"`
	Note string              `json:"note"`
}

func nonEmptyManifestBodyJSON() contract.JSON[NonEmptyManifestBody] {
	skuType := reflect.TypeFor[NonEmptyManifestSKU]()
	skuID := contract.TypeID(skuType.PkgPath() + "." + skuType.Name())
	bodyType := reflect.TypeFor[NonEmptyManifestBody]()
	bodyID := contract.TypeID(bodyType.PkgPath() + "." + bodyType.Name())
	return contract.DefineJSON[NonEmptyManifestBody](contract.Schema{
		Root: bodyID,
		Types: []contract.Type{
			{ID: bodyID, Kind: contract.ObjectKind, Properties: []contract.Property{
				{Name: "sku", Type: skuID, Required: true},
				{Name: "note", Type: "string", Required: true},
			}},
			contract.JSONType(skuID, (NonEmptyManifestSKU("")).JSONContract),
			{ID: "string", Kind: contract.StringKind},
		},
	})
}

func TestNonEmptyManifestRoundTripAndStrictDecode(t *testing.T) {
	route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "items.store", Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath("/items"))
	ep := anvilhttp.DefineEndpoint(route, anvilhttp.EmptyQuery(), anvilhttp.JSONBody(nonEmptyManifestBodyJSON()), anvilhttp.EmptyResponse(204))
	router, err := anvilhttp.NewRouter(ep.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, NonEmptyManifestBody]) (anvilhttp.NoContent, error) {
		return anvilhttp.NoContent{}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	source, err := manifest.Build(t.Context(), manifest.Sources{HTTP: router})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := source.JSON()
	if err != nil {
		t.Fatal(err)
	}
	doc, err := source.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if doc.Version != manifest.Version {
		t.Fatalf("manifest version = %d, want %d", doc.Version, manifest.Version)
	}
	if !bytes.Contains(raw, []byte(`"non_empty": true`)) {
		t.Fatalf("manifest missing non_empty on SKU type:\n%s", raw)
	}

	roundTrip, err := manifest.Decode(raw)
	if err != nil {
		t.Fatalf("Decode failed: %v", err)
	}
	again, err := roundTrip.JSON()
	if err != nil || !bytes.Equal(raw, again) {
		t.Fatalf("round-trip drifted: %v", err)
	}

	currentVersion := []byte(fmt.Sprintf(`"version": %d`, manifest.Version))
	for _, badVersion := range []int{manifest.Version - 1, manifest.Version + 1} {
		wrong := bytes.Replace(raw, currentVersion, []byte(fmt.Sprintf(`"version": %d`, badVersion)), 1)
		if _, err := manifest.Decode(wrong); err == nil {
			t.Fatalf("reader accepted unsupported manifest version %d", badVersion)
		}
	}
	unknownField := bytes.Replace(raw, []byte(`"non_empty": true`), []byte(`"non_empty": true, "future_flag": true`), 1)
	if _, err := manifest.Decode(unknownField); err == nil {
		t.Fatal("reader accepted unknown field")
	}
}
