package http_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/alexchangmy/anvil/contract"
	"github.com/alexchangmy/anvil/fault"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/value"
)

type headerParameters struct {
	Query   string
	Version string
	Device  value.Optional[string]
}

func headerVersion(name anvilhttp.HeaderName) anvilhttp.QueryParameter[headerParameters] {
	return anvilhttp.HeaderParam(name, anvilhttp.StringQuery[string](), func(q *headerParameters) *string { return &q.Version })
}

func mixedHeaderParameters() anvilhttp.Query[headerParameters] {
	return anvilhttp.DefineQuery(
		anvilhttp.OptionalHeaderParam("x-device-ID", anvilhttp.StringQuery[string](), func(q *headerParameters) *value.Optional[string] { return &q.Device }),
		headerVersion("x-app-version"),
		anvilhttp.QueryParam("X-App-Version", anvilhttp.StringQuery[string](), func(q *headerParameters) *string { return &q.Query }),
	)
}

func headerEndpoint(query anvilhttp.Query[headerParameters], options ...anvilhttp.EndpointOption) anvilhttp.Endpoint[anvilhttp.NoPath, headerParameters, anvilhttp.NoBody, anvilhttp.NoContent] {
	route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "headers.inspect", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/headers"))
	return anvilhttp.DefineEndpoint(route, query, anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204), options...)
}

func TestRequestHeaderDeclarationsRejectReservedNames(t *testing.T) {
	for _, name := range []string{
		"Authorization", "Cookie", "Content-Type", "Content-Custom", "Host", "Connection",
		"Transfer-Encoding", "Origin", "Sec-Fetch-Site", "Sec-Custom", "Idempotency-Key",
		"X-CSRF-Token", "X-XSRF-Token", "Accept-Encoding", "Access-Control-Custom",
		"If-Match", "Forwarded", "X-Forwarded-For", "X-Request-ID", "Traceparent",
	} {
		for _, spelling := range []string{name, strings.ToUpper(name), strings.ToLower(name)} {
			descriptor := anvilhttp.DefineQuery(headerVersion(anvilhttp.HeaderName(spelling)))
			if err := anvilhttp.ValidateQueryDescriptor(descriptor); !errors.Is(err, fault.Invalid) {
				t.Errorf("accepted reserved header %q: %v", spelling, err)
			}
			if err := anvilhttp.ValidateEndpoint(headerEndpoint(descriptor)); err == nil {
				t.Errorf("registered reserved header %q", spelling)
			}
		}
	}
}

func TestRequestHeaderDeclarationsRejectInvalidAndDuplicateBindings(t *testing.T) {
	for _, name := range []anvilhttp.HeaderName{"", "bad name", "x:y", "é", anvilhttp.HeaderName(strings.Repeat("x", 257))} {
		if err := anvilhttp.ValidateQueryDescriptor(anvilhttp.DefineQuery(headerVersion(name))); err == nil {
			t.Errorf("accepted invalid name %q", name)
		}
	}
	for _, second := range []anvilhttp.HeaderName{"X-App-Version", "x-app-version", "X-APP-VERSION"} {
		if err := anvilhttp.ValidateQueryDescriptor(anvilhttp.DefineQuery(headerVersion("X-App-Version"), headerVersion(second))); err == nil {
			t.Errorf("accepted duplicate name %q", second)
		}
	}
	invalid := []anvilhttp.Query[headerParameters]{
		{},
		anvilhttp.DefineQuery(anvilhttp.HeaderParam[headerParameters, string]("X-App-Version", anvilhttp.StringQuery[string](), nil)),
		anvilhttp.DefineQuery(anvilhttp.OptionalHeaderParam[headerParameters, string]("X-Device-ID", anvilhttp.StringQuery[string](), nil)),
		anvilhttp.DefineQuery(anvilhttp.HeaderParam("X-App-Version", nil, func(q *headerParameters) *string { return &q.Version })),
	}
	for _, descriptor := range invalid {
		if _, err := anvilhttp.RequestHeaderParameters(descriptor); err == nil {
			t.Error("inspected an invalid header descriptor")
		}
	}
}

func TestRequestHeaderInspectionAndQueryProjection(t *testing.T) {
	descriptor := mixedHeaderParameters()
	if err := anvilhttp.ValidateQueryDescriptor(descriptor); err != nil {
		t.Fatal("query and header with the same spelling must coexist", err)
	}
	query, err := anvilhttp.QueryParameters(descriptor)
	if err != nil || len(query) != 1 || query[0].Name != "X-App-Version" {
		t.Fatalf("query projection: %+v, %v", query, err)
	}
	headers, err := anvilhttp.RequestHeaderParameters(descriptor)
	if err != nil || len(headers) != 2 {
		t.Fatalf("header projection: %+v, %v", headers, err)
	}
	if headers[0].Name != "X-App-Version" || !headers[0].Required || headers[1].Name != "X-Device-Id" || headers[1].Required {
		t.Fatalf("canonical order/cardinality: %+v", headers)
	}
	for _, header := range headers {
		if header.Repeated || header.DefaultURL.IsSet() || header.Scalar == nil || header.Scalar.Syntax != anvilhttp.TextURLSyntax {
			t.Fatalf("header scalar metadata: %+v", header)
		}
	}
	got, err := anvilhttp.DecodeQuery(descriptor, t.Context(), "X-App-Version=query", anvilhttp.DefaultEndpointLimits().Query)
	if err != nil || got.Query != "query" || got.Version != "" || got.Device.IsSet() {
		t.Fatalf("query decoding crossed sources: %+v, %v", got, err)
	}
	wire, err := anvilhttp.EncodeQuery(descriptor, t.Context(), headerParameters{Query: "query", Version: "private", Device: value.Set("device")}, anvilhttp.DefaultEndpointLimits().Query)
	if err != nil || wire != "X-App-Version=query" {
		t.Fatalf("query encoding crossed sources: %q, %v", wire, err)
	}
	if _, err := anvilhttp.DecodeQuery(descriptor, t.Context(), "X-App-Version=query&X-Device-Id=device", anvilhttp.DefaultEndpointLimits().Query); err == nil {
		t.Fatal("header name admitted an undeclared query key")
	}
	empty, err := anvilhttp.RequestHeaderParameters(anvilhttp.EmptyQuery())
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("empty header metadata: %#v, %v", empty, err)
	}
}

func TestRequestHeaderCompositionPreservesBothSources(t *testing.T) {
	type outer struct{ Inner headerParameters }
	inner := mixedHeaderParameters()
	embedded := anvilhttp.EmbedQuery(inner, func(q *outer) *headerParameters { return &q.Inner })
	merged := anvilhttp.MergeQueries(anvilhttp.DefineQuery[outer](), embedded)
	wantHeaders, _ := anvilhttp.RequestHeaderParameters(inner)
	gotHeaders, err := anvilhttp.RequestHeaderParameters(merged)
	if err != nil || !reflect.DeepEqual(gotHeaders, wantHeaders) {
		t.Fatalf("embedded headers: %+v, %v", gotHeaders, err)
	}
	wantQuery, _ := anvilhttp.QueryParameters(inner)
	gotQuery, err := anvilhttp.QueryParameters(merged)
	if err != nil || !reflect.DeepEqual(gotQuery, wantQuery) {
		t.Fatalf("embedded query: %+v, %v", gotQuery, err)
	}
	if err := anvilhttp.ValidateQueryDescriptor(anvilhttp.MergeQueries(inner, anvilhttp.DefineQuery(headerVersion("X-APP-VERSION")))); err == nil {
		t.Fatal("merge accepted duplicate header")
	}
}

func TestRequestHeaderBindingsCannotBecomeBodyFields(t *testing.T) {
	for _, descriptor := range []anvilhttp.Query[headerParameters]{mixedHeaderParameters(), anvilhttp.DefineQuery(headerVersion("X-App-Version"))} {
		if err := anvilhttp.ValidateBodyDescriptor(anvilhttp.FormBody(descriptor)); err == nil {
			t.Fatal("form accepted a header binding")
		}
	}
	part := anvilhttp.TextPart(headerVersion("X-App-Version"))
	multipart := anvilhttp.DefineMultipart(part)
	if err := anvilhttp.ValidateMultipart(multipart); err == nil {
		t.Fatal("multipart accepted a header binding")
	}
	if _, err := anvilhttp.InspectMultipart(multipart); err == nil {
		t.Fatal("multipart exported an invalid header binding")
	}
	defaults := anvilhttp.DefineQuery(anvilhttp.DefaultQueryParam("version", anvilhttp.StringQuery[string](), "1", func(q *headerParameters) *string { return &q.Version }))
	if err := anvilhttp.ValidateBodyDescriptor(anvilhttp.FormBody(defaults)); err != nil {
		t.Fatal("existing form defaults changed", err)
	}
}

func TestRequestHeaderEndpointMetadataOwnsSnapshots(t *testing.T) {
	cases := []json.RawMessage{json.RawMessage(`"ready"`)}
	codec := anvilhttp.DescribeURL(anvilhttp.StringQuery[string](), contract.DefineScalar[string](contract.Type{ID: "HeaderState", Kind: contract.StringKind, Cases: cases}))
	parameter := anvilhttp.HeaderParam("x-state", codec, func(q *headerParameters) *string { return &q.Version })
	declarations := []anvilhttp.QueryParameter[headerParameters]{parameter}
	descriptor := anvilhttp.DefineQuery(declarations...)
	declarations[0] = headerVersion("X-Replaced")
	cases[0][1] = 'x'
	endpoint := headerEndpoint(descriptor)
	info, err := anvilhttp.InspectEndpoint(endpoint)
	if err != nil || len(info.Headers) != 1 || len(info.Query) != 0 {
		t.Fatalf("endpoint metadata: %+v, %v", info, err)
	}
	if info.Headers[0].Name != "X-State" || string(info.Headers[0].Scalar.Value.Cases[0]) != `"ready"` {
		t.Fatal("declaration was not snapshotted")
	}
	info.Headers[0].Name = "X-Mutated"
	info.Headers[0].Scalar.Value.Cases[0][1] = 'y'
	again, err := anvilhttp.InspectEndpoint(endpoint)
	if err != nil || again.Headers[0].Name != "X-State" || string(again.Headers[0].Scalar.Value.Cases[0]) != `"ready"` {
		t.Fatal("endpoint inspection aliased retained metadata", err)
	}
	router, err := anvilhttp.NewRouter(endpoint.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, headerParameters, anvilhttp.NoBody]) (anvilhttp.NoContent, error) {
		return anvilhttp.NoContent{}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	registered := router.Endpoints()
	if len(registered) != 1 || !reflect.DeepEqual(registered[0].Headers, again.Headers) {
		t.Fatal("registered endpoint omitted header metadata")
	}
	registered[0].Headers[0].Scalar.Value.Cases[0][1] = 'z'
	if string(router.Endpoints()[0].Headers[0].Scalar.Value.Cases[0]) != `"ready"` {
		t.Fatal("router inspection aliased header scalar cases")
	}
}

func TestRequestHeaderLimitsAndRegistration(t *testing.T) {
	defaults := anvilhttp.DefaultEndpointLimits()
	want := anvilhttp.RequestHeaderLimits{FieldBytes: anvilhttp.MaxHeaderValueBytes, Bytes: 16 << 10, Fields: 32, Values: 64, Issues: 16}
	if defaults.Headers != want || defaults.Headers.Validate() != nil {
		t.Fatalf("header defaults: %+v", defaults.Headers)
	}
	for _, change := range []func(*anvilhttp.RequestHeaderLimits){
		func(l *anvilhttp.RequestHeaderLimits) { l.FieldBytes = 0 },
		func(l *anvilhttp.RequestHeaderLimits) { l.Bytes = 0 },
		func(l *anvilhttp.RequestHeaderLimits) { l.Fields = 0 },
		func(l *anvilhttp.RequestHeaderLimits) { l.Values = 0 },
		func(l *anvilhttp.RequestHeaderLimits) { l.Issues = 0 },
		func(l *anvilhttp.RequestHeaderLimits) { l.FieldBytes = anvilhttp.MaxHeaderValueBytes + 1 },
		func(l *anvilhttp.RequestHeaderLimits) { l.Bytes = l.FieldBytes - 1 },
		func(l *anvilhttp.RequestHeaderLimits) { l.Values = l.Fields - 1 },
	} {
		limits := defaults
		change(&limits.Headers)
		if limits.Headers.Validate() == nil || limits.Validate() == nil {
			t.Errorf("accepted invalid header budget: %+v", limits.Headers)
		}
	}
	zero := defaults
	zero.Headers = anvilhttp.RequestHeaderLimits{}
	if zero.Validate() != nil || anvilhttp.ValidateEndpoint(headerEndpoint(anvilhttp.DefineQuery[headerParameters](), anvilhttp.Limits(zero))) != nil {
		t.Fatal("inactive header budget broke header-free endpoints")
	}
	if err := anvilhttp.ValidateEndpoint(headerEndpoint(mixedHeaderParameters(), anvilhttp.Limits(zero))); err == nil {
		t.Fatal("header declaration accepted an inactive budget")
	}
	for _, limits := range []anvilhttp.RequestHeaderLimits{
		{FieldBytes: 100, Bytes: 100, Fields: 1, Values: 1, Issues: 1},
		{FieldBytes: 1, Bytes: 2, Fields: 2, Values: 2, Issues: 1},
	} {
		settings := defaults
		settings.Headers = limits
		if err := anvilhttp.ValidateEndpoint(headerEndpoint(mixedHeaderParameters(), anvilhttp.Limits(settings))); err == nil {
			t.Errorf("accepted declarations beyond budget: %+v", limits)
		}
	}
}
