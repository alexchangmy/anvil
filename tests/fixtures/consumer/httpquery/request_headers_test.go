package httpquery_test

import (
	"context"
	"encoding/json"
	stdhttp "net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"anvil.test/consumer/httpquery"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/value"
)

func TestConsumerRequestHeaderDeclarations(t *testing.T) {
	parameters := httpquery.RequestParametersDescriptor()
	headers, err := anvilhttp.RequestHeaderParameters(parameters)
	if err != nil {
		t.Fatal(err)
	}
	if len(headers) != 2 || headers[0].Name != "X-App-Version" || !headers[0].Required ||
		headers[1].Name != "X-Device-Id" || headers[1].Required || headers[0].Repeated || headers[1].Repeated {
		t.Fatalf("required and optional header declarations: %+v", headers)
	}
	for _, header := range headers {
		if header.Scalar == nil || header.Scalar.Syntax != anvilhttp.TextURLSyntax {
			t.Fatalf("header scalar metadata missing: %+v", header)
		}
	}
	query, err := anvilhttp.QueryParameters(parameters)
	if err != nil || len(query) != 1 || query[0].Name != "q" || query[0].Required {
		t.Fatalf("query projection: %+v, %v", query, err)
	}

	endpoint := httpquery.RequestHeadersEndpoint()

	info, err := anvilhttp.InspectEndpoint(endpoint)

	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(info.Headers, headers) || !reflect.DeepEqual(info.Query, query) {
		t.Fatalf("endpoint metadata differs from generated declarations: %+v", info)
	}
	headers[0].Name = "X-Changed"
	info.Headers[1].Name = "X-Changed"
	again, err := anvilhttp.RequestHeaderParameters(httpquery.RequestParametersDescriptor())
	if err != nil || again[0].Name != "X-App-Version" || again[1].Name != "X-Device-Id" {
		t.Fatalf("inspection changed the cached descriptor: %+v, %v", again, err)
	}
}

func TestConsumerRequestHeadersRoundTrip(t *testing.T) {
	called := false
	router, err := anvilhttp.NewRouter(httpquery.RequestHeadersEndpoint().Handle(func(_ context.Context, in anvilhttp.Input[anvilhttp.NoPath, httpquery.RequestParameters, anvilhttp.NoBody]) (httpquery.RequestHeadersResponse, error) {
		called = true
		return httpquery.RequestHeadersResponse{Search: in.Query.Search, AppVersion: in.Query.AppVersion, DeviceID: in.Query.DeviceID}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	serve := func(t *testing.T, headers stdhttp.Header) *httptest.ResponseRecorder {
		t.Helper()
		called = false
		request := httptest.NewRequest("GET", "/headers?q=search", nil)
		request.Header = headers
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		vary := "," + strings.ToLower(strings.ReplaceAll(strings.Join(response.Header().Values("Vary"), ","), " ", "")) + ","
		for _, name := range []string{"x-app-version", "x-device-id"} {
			if !strings.Contains(vary, ","+name+",") {
				t.Fatalf("Vary missing %s: %s", name, vary)
			}
		}
		return response
	}
	assertEcho := func(t *testing.T, response *httptest.ResponseRecorder, want httpquery.RequestParameters) {
		t.Helper()
		var got httpquery.RequestHeadersResponse
		if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if response.Code != 200 || !called || got.Search != want.Search || got.AppVersion != want.AppVersion || got.DeviceID != want.DeviceID {
			t.Fatalf("echo: status=%d called=%t got=%+v want=%+v", response.Code, called, got, want)
		}
	}
	for _, tc := range []struct {
		name    string
		headers stdhttp.Header
		device  value.Optional[string]
	}{
		{"both", stdhttp.Header{"x-aPP-version": {"1.2"}, "X-dEVICE-id": {"device+%20"}}, value.Set("device+%20")},
		{"omitted", stdhttp.Header{"X-App-Version": {"1.2"}}, value.Optional[string]{}},
		{"empty", stdhttp.Header{"X-App-Version": {"1.2"}, "X-Device-ID": {""}}, value.Set("")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := httpquery.RequestParameters{Search: value.Set("search"), AppVersion: "1.2", DeviceID: tc.device}
			assertEcho(t, serve(t, tc.headers), want)
			encoded, err := anvilhttp.EncodeRequestHeaders(httpquery.RequestParametersDescriptor(), t.Context(), want, anvilhttp.DefaultEndpointLimits().Headers)
			if err != nil {
				t.Fatal(err)
			}
			assertEcho(t, serve(t, encoded), want)
		})
	}
	response := serve(t, stdhttp.Header{"X-Device-ID": {"device"}})
	var failure anvilhttp.ErrorResponse
	if err := json.Unmarshal(response.Body.Bytes(), &failure); err != nil {
		t.Fatal(err)
	}
	if response.Code != 400 || called || len(failure.Issues) != 1 || failure.Issues[0].Path != "/headers/X-App-Version" {
		t.Fatalf("missing required header: status=%d called=%t failure=%+v", response.Code, called, failure)
	}
}
