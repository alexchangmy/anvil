package http_test

import (
	"context"
	"fmt"
	stdhttp "net/http"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/auth/token"
	"github.com/alexchangmy/anvil/clock"
	"github.com/alexchangmy/anvil/contract"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/keyspace"
	httptest "github.com/alexchangmy/anvil/testkit/http"
	"github.com/alexchangmy/anvil/value"
)

type CallBody struct {
	Name string `json:"name"`
}
type CallReply struct {
	Path  string `json:"path"`
	Term  string `json:"term"`
	Trace string `json:"trace"`
	Name  string `json:"name"`
}
type callPath struct{ Group string }
type callQuery struct {
	Term  value.Optional[string]
	Trace string
}

func callDTO[T any](fields ...string) contract.JSON[T] {
	typ := reflect.TypeFor[T]()
	root := contract.TypeID(typ.PkgPath() + "." + typ.Name())
	properties := make([]contract.Property, len(fields))
	for i, field := range fields {
		properties[i] = contract.Property{Name: field, Type: "text", Required: true}
	}
	return contract.DefineJSON[T](contract.Schema{Root: root, Types: []contract.Type{
		{ID: root, Kind: contract.ObjectKind, Properties: properties},
		{ID: "text", Kind: contract.StringKind},
	}})
}

var nameTaken = anvilhttp.DefineError("name_taken", 409, "Name is taken")

func callEndpoint(access anvilhttp.Access) anvilhttp.Endpoint[callPath, callQuery, CallBody, CallReply] {
	route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "members.create", Method: anvilhttp.POST, Access: access}, anvilhttp.DefinePath("/groups/{group}", anvilhttp.Param("group", anvilhttp.StringPath[string](), func(p *callPath) *string { return &p.Group })))
	query := anvilhttp.DefineQuery(
		anvilhttp.OptionalQueryParam("q", anvilhttp.StringQuery[string](), func(q *callQuery) *value.Optional[string] { return &q.Term }),
		anvilhttp.HeaderParam("X-Trace", anvilhttp.StringQuery[string](), func(q *callQuery) *string { return &q.Trace }),
	)
	return anvilhttp.DefineEndpoint(route, query, anvilhttp.JSONBody(callDTO[CallBody]("name")), anvilhttp.JSONResponse(201, callDTO[CallReply]("path", "term", "trace", "name")), anvilhttp.Errors(nameTaken))
}

func callHandler(_ context.Context, in anvilhttp.Input[callPath, callQuery, CallBody]) (CallReply, error) {
	if in.Body.Name == "taken" {
		return CallReply{}, nameTaken
	}
	if in.Body.Name == "missing" {
		return CallReply{}, anvilhttp.NotFound
	}
	term, _ := in.Query.Term.Get()
	return CallReply{Path: in.Path.Group, Term: term, Trace: in.Query.Trace, Name: in.Body.Name}, nil
}

func callInput(name string) anvilhttp.Input[callPath, callQuery, CallBody] {
	return anvilhttp.Input[callPath, callQuery, CallBody]{Path: callPath{Group: "a b"}, Query: callQuery{Term: value.Set("x&y"), Trace: "trace-1"}, Body: CallBody{Name: name}}
}

func callClient(t *testing.T, registration anvilhttp.RouteRegistration) *httptest.Client {
	t.Helper()
	router, err := anvilhttp.NewRouter(registration)
	if err != nil {
		t.Fatal(err)
	}
	return httptest.New(t, router)
}

// stopped records the first fatal failure and stops the calling goroutine.
type stopped struct {
	testing.TB
	message string
}

func (s *stopped) Helper() {}
func (s *stopped) Fatalf(format string, args ...any) {
	s.message = fmt.Sprintf(format, args...)
	runtime.Goexit()
}
func (s *stopped) Fatal(args ...any) {
	s.message = fmt.Sprint(args...)
	runtime.Goexit()
}

func fatalMessage(t *testing.T, run func(testing.TB)) string {
	t.Helper()
	recorder := &stopped{TB: t}
	done := make(chan struct{})
	go func() {
		defer close(done)
		run(recorder)
	}()
	<-done
	return recorder.message
}

func TestCallUsesTheEndpointDescriptors(t *testing.T) {
	endpoint := callEndpoint(anvilhttp.Public)
	client := callClient(t, endpoint.Handle(callHandler))
	reply, response := httptest.Call(t, client, endpoint, callInput("Ada"))
	if response.Status() != 201 || reply != (CallReply{Path: "a b", Term: "x&y", Trace: "trace-1", Name: "Ada"}) {
		t.Fatal("typed call changed values", response.Status(), reply)
	}
	httptest.CallError(t, client, endpoint, callInput("taken"), nameTaken)
	envelope, _ := httptest.CallError(t, client, endpoint, callInput("missing"), anvilhttp.NotFound)
	if envelope.Code != anvilhttp.NotFound {
		t.Fatal("unexpected envelope", envelope)
	}
	failed := fatalMessage(t, func(tb testing.TB) { httptest.Call(tb, client, endpoint, callInput("taken")) })
	if !strings.Contains(failed, "409") || !strings.Contains(failed, `"name_taken"`) {
		t.Fatal("failure lacks the envelope", failed)
	}
	for name, run := range map[string]func(testing.TB){
		"success": func(tb testing.TB) { httptest.CallError(tb, client, endpoint, callInput("Ada"), nameTaken) },
		"other": func(tb testing.TB) {
			httptest.CallError(tb, client, endpoint, callInput("taken"), anvilhttp.Conflict)
		},
		"custom": func(tb testing.TB) {
			httptest.CallError(tb, client, endpoint, callInput("taken"), anvilhttp.ErrorCode("name_taken"))
		},
	} {
		if fatalMessage(t, run) == "" {
			t.Fatal("unmet expectation passed", name)
		}
	}
}

func TestCallRefusesNonJSONEndpoints(t *testing.T) {
	route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "members.upload", Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath("/upload"))
	fields := anvilhttp.DefineQuery(anvilhttp.OptionalQueryParam("q", anvilhttp.StringQuery[string](), func(q *callQuery) *value.Optional[string] { return &q.Term }))
	form := anvilhttp.DefineEndpoint(route, anvilhttp.EmptyQuery(), anvilhttp.FormBody(fields), anvilhttp.EmptyResponse(204))
	client := callClient(t, form.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, callQuery]) (anvilhttp.NoContent, error) {
		return anvilhttp.NoContent{}, nil
	}))
	failed := fatalMessage(t, func(tb testing.TB) {
		httptest.Call(tb, client, form, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, callQuery]{})
	})
	if !strings.Contains(failed, "members.upload") || !strings.Contains(failed, "request body") {
		t.Fatal("form endpoint was not refused clearly", failed)
	}
}

func TestCallReturnsTheStatusOfAMultiStatusResponse(t *testing.T) {
	route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "members.upsert", Method: anvilhttp.PUT, Access: anvilhttp.Public}, anvilhttp.StaticPath("/members"))
	endpoint := anvilhttp.DefineEndpoint(route, anvilhttp.EmptyQuery(), anvilhttp.JSONBody(callDTO[CallBody]("name")), anvilhttp.JSONResponses(callDTO[CallBody]("name"), 200, 201))
	client := callClient(t, endpoint.Handle(func(_ context.Context, in anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, CallBody]) (anvilhttp.Statused[CallBody], error) {
		status := 200
		if in.Body.Name == "new" {
			status = 201
		}
		return anvilhttp.Statused[CallBody]{Status: status, Value: in.Body}, nil
	}))
	for name, status := range map[string]int{"new": 201, "known": 200} {
		result, response := httptest.Call(t, client, endpoint, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, CallBody]{Body: CallBody{Name: name}})
		if result != (anvilhttp.Statused[CallBody]{Status: status, Value: CallBody{Name: name}}) || response.Status() != status {
			t.Fatal("multi-status call changed values", name, result, response.Status())
		}
	}
}

func TestCallRefusesACredentialResponseBeforeSending(t *testing.T) {
	route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "members.login", Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath("/login"))
	endpoint := anvilhttp.DefineEndpoint(route, anvilhttp.EmptyQuery(), anvilhttp.JSONBody(callDTO[CallBody]("name")), anvilhttp.TokenResponse[member, int64](200, clock.System{}))
	client := callClient(t, endpoint.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, CallBody]) (token.Issued[member, int64], error) {
		return token.Issued[member, int64]{}, anvilhttp.Unauthenticated
	}))
	input := anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, CallBody]{Body: CallBody{Name: "Ada"}}
	failed := fatalMessage(t, func(tb testing.TB) { httptest.Call(tb, client, endpoint, input) })
	if !strings.HasPrefix(failed, "typed endpoint call: ") || !strings.Contains(failed, "members.login") || !strings.Contains(failed, "delivers credentials") {
		t.Fatal("credential response was not refused before the call", failed)
	}
	// A failure stays checkable: this in-process request is cleartext, which the
	// credential route refuses.
	httptest.CallError(t, client, endpoint, input, anvilhttp.BadRequest)
}

type lookupBackend struct{ tokenBackend }

func (b *lookupBackend) Lookup(_ context.Context, _ token.Address, digest token.Digest, _ bool) (value.Optional[token.Record], error) {
	if b.saved.AccessHash.Equal(digest) {
		return value.Set(b.saved), nil
	}
	return value.Optional[token.Record]{}, nil
}

func TestCallAcceptsAnAuthenticatedEndpoint(t *testing.T) {
	provider := auth.DefineProvider("members", member{}.reference(), func(_ context.Context, id int64) (value.Optional[member], error) { return value.Set(member{id}), nil }, func(context.Context, member) (bool, error) { return true, nil })
	store, err := token.NewStore(&lookupBackend{}, token.DefaultConfig(keyspace.Namespace{Application: "testkit", Environment: "test"}))
	if err != nil {
		t.Fatal(err)
	}
	allowed, err := auth.NewAccessScopes(auth.DefineAccessScope[member]("members.create"))
	if err != nil {
		t.Fatal(err)
	}
	tokens, err := token.New(store, "api", provider, "bearer", allowed)
	if err != nil {
		t.Fatal(err)
	}
	guard := tokens.Guard()
	registry, err := auth.NewRegistry(auth.DefaultConfig(), guard.Registration())
	if err != nil {
		t.Fatal(err)
	}
	transport, err := anvilhttp.NewAuthentication(registry, anvilhttp.BearerCredential(guard.Source()))
	if err != nil {
		t.Fatal(err)
	}
	binding, err := anvilhttp.BindGuard(transport, guard)
	if err != nil {
		t.Fatal(err)
	}
	proof, err := auth.NewProof(member{7}.reference(), auth.Authenticated)
	if err != nil {
		t.Fatal(err)
	}
	guarded := anvilhttp.Authenticated(callEndpoint(anvilhttp.Guarded), binding, anvilhttp.AllOf(anvilhttp.Scopes(allowed)))
	client := callClient(t, guarded.Handle(func(ctx context.Context, _ member, in anvilhttp.Input[callPath, callQuery, CallBody]) (CallReply, error) {
		return callHandler(ctx, in)
	}))
	httptest.CallError(t, client, guarded, callInput("Ada"), anvilhttp.Unauthenticated)
	acting := httptest.ActingAsToken(t, client, tokens, proof, token.IssueOptions[member]{Name: "test", Scopes: allowed})
	if reply, _ := httptest.Call(t, acting, guarded, callInput("Ada")); reply.Name != "Ada" {
		t.Fatal("unexpected reply", reply)
	}
}

func TestStatusFailureDescribesOnlyPublicData(t *testing.T) {
	client := httptest.New(t, stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		if r.URL.Path == "/envelope" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(422)
			_, _ = w.Write([]byte(`{"status":422,"error_code":"validation_failed","message":"Validation failed","request_id":"req-1","issues":[{"path":"/body/name","code":"required","message":"Name is required"}]}`))
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(500)
		_, _ = w.Write([]byte("private page"))
	}))
	for path, wanted := range map[string][]string{
		"/envelope": {"validation_failed", "req-1", "/body/name", "Name is required"},
		"/page":     {"12 bytes", "text/html"},
	} {
		response, err := client.Do(t.Context(), client.Get(path))
		if err != nil {
			t.Fatal(err)
		}
		recorder := &formatted{TB: t}
		httptest.AssertStatus(recorder, response, 200)
		for _, want := range wanted {
			if !strings.Contains(recorder.message, want) {
				t.Fatal("status failure lacks", want, recorder.message)
			}
		}
		if strings.Contains(recorder.message, "private") {
			t.Fatal("status failure printed a non-envelope body", recorder.message)
		}
	}
}

type formatted struct {
	testing.TB
	message string
}

func (f *formatted) Helper() {}
func (f *formatted) Errorf(format string, args ...any) {
	f.message = fmt.Sprintf(format, args...)
}
