package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"

	stdhttp "net/http"

	"github.com/alexchangmy/anvil/fault"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/value"
)

type accessRecord struct {
	Status    int     `json:"status"`
	ErrorCode *string `json:"error_code"`
	Reason    *string `json:"reason"`
	Guard     *string `json:"guard"`
	ActorType *string `json:"actor_type"`
	ActorID   *string `json:"actor_id"`
}

// accessLog serves handler with config and returns the completion record of each request.
func accessLog(t *testing.T, handler stdhttp.Handler, change func(*anvilhttp.ServerConfig), requests ...*stdhttp.Request) []accessRecord {
	t.Helper()
	var output bytes.Buffer
	settings := config()
	settings.AccessLog = true
	if change != nil {
		change(&settings)
	}
	server, err := anvilhttp.Prepare(handler, settings, slog.New(slog.NewJSONHandler(&output, nil)))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	finished := make(chan error, 1)
	go func() { finished <- server.Run(ctx) }()
	address, err := server.Ready(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	requester := client(t)
	for _, request := range requests {
		request.URL.Scheme, request.URL.Host = "http", address
		response, err := requester.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		_ = response.Body.Close()
	}
	// The server has written every record when Run returns.
	cancel()
	if err := await(t, finished); err != nil && !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	var records []accessRecord
	for line := range strings.Lines(output.String()) {
		if !strings.Contains(line, `"msg":"HTTP request completed"`) {
			continue
		}
		var record accessRecord
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			t.Fatal(err)
		}
		records = append(records, record)
	}
	if len(records) != len(requests) {
		t.Fatal("completion records", len(records), output.String())
	}
	return records
}

func accessRequest(t *testing.T, method, path string, header ...string) *stdhttp.Request {
	t.Helper()
	request, err := stdhttp.NewRequestWithContext(t.Context(), method, path, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(header); i += 2 {
		request.Header.Set(header[i], header[i+1])
	}
	return request
}

func textOf(value *string) string {
	if value == nil {
		return "-"
	}
	return *value
}

func TestAccessLogNamesTheErrorCodeAndTheReasonOfARefusal(t *testing.T) {
	handler := stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		switch r.URL.Path {
		case "/ok":
			w.WriteHeader(204)
		case "/late":
			w.WriteHeader(200)
			_ = anvilhttp.WriteError(w, r, anvilhttp.NotFound)
		case "/plain":
			w.WriteHeader(404)
		default:
			_ = anvilhttp.WriteError(w, r, anvilhttp.DefineError("invoice.locked", 409, "The invoice is locked"))
		}
	})
	credentials, err := anvilhttp.ApplyMiddleware(handler,
		anvilhttp.TrustedProxy(anvilhttp.TrustedProxyConfig{Proxies: []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")}, OriginHeaders: []anvilhttp.ProxyOriginHeader{anvilhttp.ProxySchemeHeader("X-Forwarded-Proto")}}),
		anvilhttp.CredentialRequests())
	if err != nil {
		t.Fatal(err)
	}
	_, web, _ := sessionGuardBinding(t)
	browser, err := anvilhttp.ApplyMiddleware(handler, web.Middleware())
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		handler      stdhttp.Handler
		request      *stdhttp.Request
		status       int
		code, reason string
	}{
		{handler, accessRequest(t, "GET", "/ok"), 204, "-", "-"},
		{handler, accessRequest(t, "GET", "/late"), 200, "-", "-"},
		{handler, accessRequest(t, "GET", "/plain"), 404, "-", "-"},
		{handler, accessRequest(t, "GET", "/invoice"), 409, "invoice.locked", "-"},
		{credentials, accessRequest(t, "POST", "/ok", "X-Forwarded-Proto", "https"), 204, "-", "-"},
		{credentials, accessRequest(t, "GET", "/ok", "X-Forwarded-Proto", "https"), 405, "method_not_allowed", "-"},
		{credentials, accessRequest(t, "POST", "/ok"), 400, "bad_request", "https_required"},
		{credentials, accessRequest(t, "POST", "/ok", "X-Forwarded-Proto", "ftp"), 400, "bad_request", "proxy_headers_invalid"},
		// The cookie of a browser session is Secure, so also a request that only reads needs HTTPS.
		{browser, accessRequest(t, "GET", "/ok"), 400, "bad_request", "https_required"},
	} {
		record := accessLog(t, test.handler, nil, test.request)[0]
		if record.Status != test.status || textOf(record.ErrorCode) != test.code || textOf(record.Reason) != test.reason {
			t.Errorf("%s %s: status %d, error_code %s, reason %s; want %d, %s, %s", test.request.Method, test.request.URL.Path, record.Status, textOf(record.ErrorCode), textOf(record.Reason), test.status, test.code, test.reason)
		}
	}
}

func TestAccessLogNamesTheActorOnlyWhenAsked(t *testing.T) {
	var loads atomic.Int32
	registry, guard, _ := authSetup(t, "bearer", &loads)
	transport, err := anvilhttp.NewAuthentication(registry, anvilhttp.BearerCredential("bearer"))
	if err != nil {
		t.Fatal(err)
	}
	binding := authBinding(t, transport, guard)
	served := func(context.Context, authAccount, authInput) (anvilhttp.NoContent, error) {
		return anvilhttp.NoContent{}, nil
	}
	router := newAuthRouter(t, anvilhttp.Authenticated(authEndpoint(anvilhttp.Guarded), binding, binding.AnyActor()).Handle(served))
	scoped := newAuthRouter(t, anvilhttp.Authenticated(authEndpoint(anvilhttp.Guarded), binding, anvilhttp.AllOf(anvilhttp.Scopes(alternativeScopes(t, "forms.submit")))).Handle(served))
	either := newAuthRouter(t, anvilhttp.Authenticated(authEndpoint(anvilhttp.Guarded), binding, anvilhttp.AnyOf(
		anvilhttp.AllOf(anvilhttp.Scopes(alternativeScopes(t, "forms.submit"))),
		anvilhttp.AllOf(anvilhttp.Scopes(alternativeScopes(t, "profile.write"))),
	)).Handle(served))
	optional := newAuthRouter(t, anvilhttp.OptionallyAuthenticated(authEndpoint(anvilhttp.Public), binding).Handle(func(context.Context, value.Optional[authAccount], authInput) (anvilhttp.NoContent, error) {
		return anvilhttp.NoContent{}, nil
	}))
	withActor := func(c *anvilhttp.ServerConfig) { c.AccessLogActor = true }
	for _, test := range []struct {
		name    string
		handler stdhttp.Handler
		change  func(*anvilhttp.ServerConfig)
		token   string
		status  int
		actor   string
	}{
		{"off", router, nil, "valid", 204, "- - -"},
		{"on", router, withActor, "valid", 204, "api auth_accounts 1"},
		{"another account", router, withActor, "other", 204, "api auth_accounts 2"},
		{"no account", router, withActor, "expired", 401, "- - -"},
		{"scope refused", scoped, withActor, "unscoped", 403, "api auth_accounts 1"},
		{"every alternative refused", either, withActor, "unscoped", 403, "api auth_accounts 1"},
		{"optional with an account", optional, withActor, "valid", 204, "api auth_accounts 1"},
		{"optional without an account", optional, withActor, "", 204, "- - -"},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := accessRequest(t, "GET", "/profile")
			if test.token != "" {
				request.Header.Set("Authorization", "Bearer "+test.token)
			}
			record := accessLog(t, test.handler, test.change, request)[0]
			if actor := textOf(record.Guard) + " " + textOf(record.ActorType) + " " + textOf(record.ActorID); record.Status != test.status || actor != test.actor {
				t.Fatalf("status %d, actor %q; want %d, %q", record.Status, actor, test.status, test.actor)
			}
		})
	}
}

func TestAccessLogActorNeedsTheAccessLog(t *testing.T) {
	c := anvilhttp.DefaultServerConfig()
	c.AccessLogActor = true
	if err := c.Validate(); !errors.Is(err, fault.Invalid) || !strings.Contains(err.Error(), "access_log") {
		t.Fatal("a setting without an effect was accepted", err)
	}
	c.AccessLog = true
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}

type DrainEvent struct {
	Name string `json:"name"`
}

func TestEventStreamEndsCleanlyWhenTheServerDrains(t *testing.T) {
	for _, selects := range []bool{true, false} {
		sent := make(chan struct{})
		router := newAuthRouter(t, anvilhttp.HandleRaw(anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "events", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/events")), func(w stdhttp.ResponseWriter, r *stdhttp.Request, _ anvilhttp.NoPath) {
			_ = anvilhttp.ServeEvents(w, r, detectorDTO[DrainEvent](t), anvilhttp.DefaultEventStreamConfig(), func(ctx context.Context, sink *anvilhttp.EventSink[DrainEvent]) error {
				if err := sink.Send(ctx, anvilhttp.Event[DrainEvent]{Data: DrainEvent{Name: "first"}}); err != nil {
					return err
				}
				close(sent)
				draining := sink.Draining()
				if !selects {
					draining = nil
				}
				select {
				case <-draining:
					// The stream still accepts events here.
					return sink.Send(ctx, anvilhttp.Event[DrainEvent]{Data: DrainEvent{Name: "last"}})
				case <-ctx.Done():
					return ctx.Err()
				}
			})
		}))
		_, origin, cancel, finished := start(t, router, quietLogger())
		response, err := client(t).Get(origin + "/events")
		if err != nil {
			t.Fatal(err)
		}
		await(t, sent)
		cancel()
		var body bytes.Buffer
		_, readErr := body.ReadFrom(response.Body)
		_ = response.Body.Close()
		stopped := await(t, finished)
		if selects {
			if readErr != nil || !strings.Contains(body.String(), `{"name":"last"}`) || errors.Is(stopped, context.DeadlineExceeded) {
				t.Fatal("the stream did not end normally", readErr, body.String(), stopped)
			}
		} else if readErr == nil || !errors.Is(stopped, context.DeadlineExceeded) {
			t.Fatal("a stream that the server cut looked complete, or did not hold the shutdown", readErr, stopped)
		}
	}
}
