package httpquery_test

import (
	"testing"

	"anvil.test/consumer/httpquery"
	"github.com/alexchangmy/anvil/contract"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

func TestGeneratedURLAndDTOShareScalarIdentity(t *testing.T) {
	const expected contract.TypeID = "anvil.test/consumer/httpquery.Priority"
	path, err := anvilhttp.PathParameters(httpquery.PriorityPathDescriptor())
	if err != nil || len(path) != 1 || path[0].Scalar == nil || path[0].Scalar.Value.ID != expected {
		t.Fatal("path source identity", err)
	}
	query, err := anvilhttp.QueryParameters(httpquery.PriorityQueryDescriptor())
	if err != nil || len(query) != 1 || query[0].Scalar == nil || query[0].Scalar.Value.ID != expected {
		t.Fatal("query source identity", err)
	}
	schema, err := httpquery.PriorityResponseJSON().Description()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, typ := range schema.Types {
		if typ.ID == expected {
			found = true
			if typ.Kind != contract.IntegerKind || typ.Bits != 8 || typ.Signed {
				t.Fatal("source shape changed")
			}
		}
	}
	if !found {
		t.Fatal("DTO scalar source missing")
	}
	request, err := anvilhttp.DecodeQuery(httpquery.PriorityQueryDescriptor(), t.Context(), "priority=255", anvilhttp.QueryLimits{Bytes: 128, Pairs: 4, Issues: 4})
	if err != nil || request.Priority != 255 {
		t.Fatal("priority decode", err)
	}
	if _, err := anvilhttp.DecodeQuery(httpquery.PriorityQueryDescriptor(), t.Context(), "priority=256", anvilhttp.QueryLimits{Bytes: 128, Pairs: 4, Issues: 4}); err == nil {
		t.Fatal("priority width not preserved")
	}
}
