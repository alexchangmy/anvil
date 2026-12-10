package http_test

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/alexchangmy/anvil/fault"
	anvilhttp "github.com/alexchangmy/anvil/http"
	httptestkit "github.com/alexchangmy/anvil/testkit/http"
	"github.com/alexchangmy/anvil/value"
)

func TestRequestHeaderEncodeRealOutboundRoundTrip(t *testing.T) {
	seen := make(chan headerParameters, 1)
	router, err := anvilhttp.NewRouter(headerEndpoint(mixedHeaderParameters()).Handle(func(_ context.Context, in anvilhttp.Input[anvilhttp.NoPath, headerParameters, anvilhttp.NoBody]) (anvilhttp.NoContent, error) {
		seen <- in.Query
		return anvilhttp.NoContent{}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	client := httptestkit.New(t, router)
	input := headerParameters{Query: "query + value", Version: "1,2+%20", Device: value.Set("")}
	headers, err := anvilhttp.EncodeRequestHeaders(mixedHeaderParameters(), t.Context(), input, anvilhttp.DefaultEndpointLimits().Headers)
	if err != nil {
		t.Fatal(err)
	}
	if headers.Get("X-App-Version") != input.Version || len(headers.Values("X-Device-ID")) != 1 {
		t.Fatal("header encoding changed text or presence")
	}
	location, err := headerEndpoint(mixedHeaderParameters()).URL(t.Context(), anvilhttp.NoPath{}, input)
	if err != nil {
		t.Fatal(err)
	}
	request := client.Get(location)
	for name, lines := range headers {
		for _, line := range lines {
			request = request.Header(name, line)
		}
	}
	response, err := client.Do(t.Context(), request)
	if err != nil || response.Status() != 204 {
		t.Fatalf("outbound round trip: %v, %d", err, response.Status())
	}
	if got := <-seen; got != input {
		t.Fatalf("got %+v want %+v", got, input)
	}
	headers.Set("X-App-Version", "changed")
	again, err := anvilhttp.EncodeRequestHeaders(mixedHeaderParameters(), t.Context(), input, anvilhttp.DefaultEndpointLimits().Headers)
	if err != nil || again.Get("X-App-Version") != input.Version {
		t.Fatal("encoder shared its output")
	}
}

func TestRequestHeaderFramingPrecedesCodecsAndContainsFailures(t *testing.T) {
	calls := 0
	codec := &queryFuncCodec{parse: func(text string) (string, error) { calls++; return text, nil }}
	d := anvilhttp.DefineQuery(anvilhttp.HeaderParam("X-Text", codec, func(q *queryCustom) *string { return &q.Text }))
	route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "headers.callbacks", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/headers"))
	e := anvilhttp.DefineEndpoint(route, d, anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204))
	router, err := anvilhttp.NewRouter(e.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, queryCustom, anvilhttp.NoBody]) (anvilhttp.NoContent, error) {
		return anvilhttp.NoContent{}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	for _, lines := range [][]string{nil, {"a", "b"}, {"private\nvalue"}} {
		r := httptest.NewRequest("GET", "/headers", nil)
		r.Header["X-Text"] = lines
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		if w.Code != 400 || calls != 0 {
			t.Fatal("codec ran before framing validation", w.Code, calls)
		}
	}
	codec.parse = func(string) (string, error) { panic("private header panic") }
	r := httptest.NewRequest("GET", "/headers", nil)
	r.Header.Set("X-Text", "ok")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, r)
	if w.Code != 500 {
		t.Fatal("callback failure attributed to input", w.Code)
	}
	codec.format = func(string) (string, error) { panic("private formatter panic") }
	if out, err := anvilhttp.EncodeRequestHeaders(d, t.Context(), queryCustom{}, anvilhttp.DefaultEndpointLimits().Headers); out != nil || !errors.Is(err, fault.Internal) {
		t.Fatal("formatter panic escaped", err)
	}
}

func TestRequestHeaderEncodeRejectsUnsafeOrExcessiveOutput(t *testing.T) {
	for _, text := range []string{" lead", "trail\t", "é", "private\nvalue"} {
		headers, err := anvilhttp.EncodeRequestHeaders(mixedHeaderParameters(), t.Context(), headerParameters{Version: text}, anvilhttp.DefaultEndpointLimits().Headers)
		var failure *anvilhttp.RequestHeaderError
		if headers != nil || !errors.As(err, &failure) {
			t.Fatalf("accepted unsafe output %q: %v", text, err)
		}
		if failure.Issues()[0].Path != "/X-App-Version" {
			t.Fatal("wrong encoded issue path")
		}
	}
	limits := anvilhttp.DefaultEndpointLimits().Headers
	limits.FieldBytes = 2
	if out, err := anvilhttp.EncodeRequestHeaders(mixedHeaderParameters(), t.Context(), headerParameters{Version: "123"}, limits); err == nil || out != nil {
		t.Fatal("field limit bypassed")
	}
	limits.FieldBytes, limits.Bytes = 27, 27
	if out, err := anvilhttp.EncodeRequestHeaders(mixedHeaderParameters(), t.Context(), headerParameters{Version: "123", Device: value.Set("123")}, limits); err == nil || out != nil {
		t.Fatal("aggregate limit bypassed")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := anvilhttp.EncodeRequestHeaders(mixedHeaderParameters(), ctx, headerParameters{}, limits); !errors.Is(err, context.Canceled) {
		t.Fatal("cancellation lost", err)
	}
	if _, err := anvilhttp.EncodeRequestHeaders(mixedHeaderParameters(), nil, headerParameters{}, limits); err == nil {
		t.Fatal("nil context accepted")
	}
	empty, err := anvilhttp.EncodeRequestHeaders(anvilhttp.EmptyQuery(), t.Context(), anvilhttp.NoQuery{}, anvilhttp.RequestHeaderLimits{})
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatal("header-free encoder failed", err)
	}
}
