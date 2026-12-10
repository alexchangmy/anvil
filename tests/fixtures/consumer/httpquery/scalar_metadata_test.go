package httpquery_test

import (
	"testing"

	"anvil.test/consumer/httpendpoints"
	"anvil.test/consumer/httpkernel"
	"anvil.test/consumer/httpquery"
	"github.com/alexchangmy/anvil/contract"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

func TestGeneratedURLScalarMetadataReusesTypedEnumAndModelDeclarations(t *testing.T) {
	parameters, err := anvilhttp.QueryParameters(httpquery.SearchParameters)
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]anvilhttp.QueryParameterInfo{}
	for _, parameter := range parameters {
		if parameter.Scalar == nil {
			t.Fatalf("generated parameter %s lost its codec metadata", parameter.Name)
		}
		found[parameter.Name] = parameter
	}
	if !found["user"].Required || found["user"].Scalar.Syntax != anvilhttp.ModelIDURLSyntax || found["user"].Scalar.Value.Format != contract.UUIDFormat {
		t.Fatal("model-owned identity metadata missing")
	}
	status := found["status"]
	if !status.Repeated || status.Scalar.Syntax != anvilhttp.EnumURLSyntax || len(status.Scalar.Value.Cases) != 2 {
		t.Fatalf("generated imported enum metadata: %+v", status)
	}
	if found["q"].Required || found["q"].Scalar.Value.Kind != contract.StringKind {
		t.Fatal("optional string metadata missing")
	}
	path, err := anvilhttp.PathParameters(httpkernel.UserFeedPathDescriptor())
	if err != nil {
		t.Fatal(err)
	}
	seenEnum := false
	for _, parameter := range path {
		if parameter.Scalar == nil {
			t.Fatal("generated path has no scalar metadata")
		}
		if parameter.Scalar.Syntax == anvilhttp.EnumURLSyntax {
			seenEnum = true
		}
	}
	if !seenEnum {
		t.Fatal("generated path enum descriptor missing")
	}
	endpoint, err := anvilhttp.InspectEndpoint(httpendpoints.Update)
	if err != nil || len(endpoint.Path) != 1 || endpoint.Path[0].Scalar == nil || endpoint.Body == nil || endpoint.Response == nil {
		t.Fatalf("complete endpoint input metadata: %+v %v", endpoint, err)
	}
}

func TestCustomTrackingScalarRetainsDomainParsingAndTypedMetadata(t *testing.T) {
	parameters := httpquery.TrackingParameters()
	metadata, err := anvilhttp.QueryParameters(parameters)
	if err != nil || len(metadata) != 1 || metadata[0].Required || metadata[0].Scalar == nil ||
		metadata[0].Scalar.Syntax != anvilhttp.CustomURLSyntax || metadata[0].Scalar.Value.Kind != contract.StringKind {
		t.Fatalf("custom typed scalar metadata: %+v %v", metadata, err)
	}
	limits := anvilhttp.QueryLimits{Bytes: 1024, Pairs: 8, Issues: 8}
	input, err := anvilhttp.DecodeQuery(parameters, t.Context(), "tracking=track_123", limits)
	if err != nil {
		t.Fatal(err)
	}
	code, present := input.Code.Get()
	if !present || code != httpquery.TrackingCode("track_123") {
		t.Fatal("custom value type or presence was lost")
	}
	encoded, err := anvilhttp.EncodeQuery(parameters, t.Context(), input, limits)
	if err != nil || encoded != "tracking=track_123" {
		t.Fatal("custom scalar did not round trip", encoded, err)
	}
	if invalid, err := anvilhttp.DecodeQuery(parameters, t.Context(), "tracking=not-tracking", limits); err == nil || invalid.Code.IsSet() {
		t.Fatal("metadata replaced the domain parser or returned partial input")
	}
}
