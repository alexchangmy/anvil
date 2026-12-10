package http_test

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	anvilhttp "github.com/alexchangmy/anvil/http"
)

type customHandlerTransport struct {
	anvilhttp.Endpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, anvilhttp.NoContent]
}

func (c customHandlerTransport) Handle(handler anvilhttp.Handler[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, anvilhttp.NoContent]) anvilhttp.RouteRegistration {
	return c.Endpoint.Handle(handler)
}
func (c customHandlerTransport) Validate() error {
	return anvilhttp.ValidateEndpoint(c.Endpoint)
}
func (c customHandlerTransport) Description() (anvilhttp.EndpointInfo, error) {
	return anvilhttp.InspectEndpoint(c.Endpoint)
}

type customAuthenticatedTransport struct {
	anvilhttp.AuthenticatedEndpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, authAccount, anvilhttp.NoContent]
}

func (c customAuthenticatedTransport) Handle(handler func(context.Context, authAccount, authInput) (anvilhttp.NoContent, error)) anvilhttp.RouteRegistration {
	return c.AuthenticatedEndpoint.Handle(handler)
}
func (c customAuthenticatedTransport) Validate() error {
	return anvilhttp.ValidateAuthenticated(c.AuthenticatedEndpoint)
}
func (c customAuthenticatedTransport) Description() (anvilhttp.EndpointInfo, error) {
	return anvilhttp.InspectAuthenticated(c.AuthenticatedEndpoint)
}

func TestAfterValidationNilHandlerReturnsInternalError(t *testing.T) {
	endpoint := anvilhttp.DefineEndpoint(
		anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "test.late", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/test-late")),
		anvilhttp.EmptyQuery(),
		anvilhttp.EmptyBody(),
		anvilhttp.EmptyResponse(204),
	)
	transport := anvilhttp.AfterValidation(customHandlerTransport{endpoint})
	registration := transport.HandleBound(func(ctx context.Context, input anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (anvilhttp.Handler[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, anvilhttp.NoContent], error) {
		return nil, nil
	})
	router, err := anvilhttp.NewRouter(registration)
	if err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest("GET", "/test-late", nil))
	if recorder.Code != 500 {
		t.Fatalf("status = %d, want 500", recorder.Code)
	}
	var failure anvilhttp.ErrorResponse
	if err := json.NewDecoder(recorder.Body).Decode(&failure); err != nil {
		t.Fatal(err)
	}
	if failure.Code != anvilhttp.InternalError {
		t.Fatalf("code = %s, want %s", failure.Code, anvilhttp.InternalError)
	}
}

func TestAfterAuthenticatedValidationNilHandlerReturnsInternalError(t *testing.T) {
	var loads atomic.Int32
	registry, guard, _ := authSetup(t, "bearer", &loads)
	transport, err := anvilhttp.NewAuthentication(registry, anvilhttp.BearerCredential("bearer"))
	if err != nil {
		t.Fatal(err)
	}
	binding := authBinding(t, transport, guard)
	authEndpoint := anvilhttp.Authenticated(authEndpoint(anvilhttp.Guarded), binding, binding.AnyActor())
	lateTransport := anvilhttp.AfterAuthenticatedValidation(customAuthenticatedTransport{authEndpoint})
	registration := lateTransport.HandleBound(func(ctx context.Context, actor authAccount, input authInput) (func(context.Context, authAccount, authInput) (anvilhttp.NoContent, error), error) {
		return nil, nil
	})
	router := newAuthRouter(t, registration)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("GET", "/profile", nil)
	request.Header.Set("Authorization", "Bearer valid")
	router.ServeHTTP(recorder, request)
	if recorder.Code != 500 {
		t.Fatalf("status = %d, want 500", recorder.Code)
	}
	var failure anvilhttp.ErrorResponse
	if err := json.NewDecoder(recorder.Body).Decode(&failure); err != nil {
		t.Fatal(err)
	}
	if failure.Code != anvilhttp.InternalError {
		t.Fatalf("code = %s, want %s", failure.Code, anvilhttp.InternalError)
	}
}
