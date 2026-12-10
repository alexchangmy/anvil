package http_test

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/alexchangmy/anvil/fault"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/storage"
	storagehttp "github.com/alexchangmy/anvil/storage/http"
)

func TestResponseErrorPreservesMappingAndCause(t *testing.T) {
	for _, tc := range []struct {
		name  string
		cause error
		want  anvilhttp.ErrorCode
	}{
		{"missing", storage.Failure(storage.NotFound, storage.OpenOperation, storage.NotApplicable, nil), anvilhttp.NotFound},
		{"forbidden", storage.Failure(storage.Forbidden, storage.OpenOperation, storage.NotApplicable, nil), anvilhttp.Forbidden},
		{"precondition", storage.Failure(storage.PreconditionFailed, storage.OpenOperation, storage.NotApplicable, nil), anvilhttp.PreconditionFailed},
		{"range", storage.Failure(storage.RangeNotSatisfiable, storage.OpenOperation, storage.NotApplicable, nil), anvilhttp.RangeNotSatisfiable},
		{"limit", storage.Failure(storage.LimitExceeded, storage.OpenOperation, storage.NotApplicable, nil), anvilhttp.Unavailable},
		{"closed", storage.Failure(storage.Closed, storage.OpenOperation, storage.NotApplicable, nil), anvilhttp.Unavailable},
		{"unclassified storage", storage.Failure(storage.Unavailable, storage.OpenOperation, storage.NotApplicable, nil), anvilhttp.InternalError},
		{"overloaded", fault.Overloaded, anvilhttp.Unavailable},
		{"deadline", context.DeadlineExceeded, anvilhttp.Unavailable},
		{"canceled", context.Canceled, anvilhttp.Unavailable},
		{"unknown", errors.New("private adapter failure"), anvilhttp.InternalError},
		{"bare code", storage.NotFound, anvilhttp.InternalError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cause := fmt.Errorf("application read: %w", tc.cause)
			got := storagehttp.ResponseError(cause)
			if !errors.Is(got, tc.want) || !errors.Is(got, cause) {
				t.Fatal("response classification or cause changed")
			}
		})
	}
	if err := storagehttp.ResponseError(nil); err != nil {
		t.Fatalf("nil mapped to %v", err)
	}
}

func TestResponseErrorInsideApplicationStreamSource(t *testing.T) {
	disk, key, _ := testDisk(t)
	if err := disk.Delete(t.Context(), key, storage.DeleteOptions{}); err != nil {
		t.Fatal(err)
	}
	endpoint := anvilhttp.DefineEndpoint(anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "files.application", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/file")), anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.StreamResponse("text/plain"))
	opened := false
	router, err := anvilhttp.NewRouter(endpoint.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (anvilhttp.Stream, error) {
		return anvilhttp.StreamFrom(func(ctx context.Context) (anvilhttp.StreamContent, error) {
			opened = true
			_, _, err := disk.Open(ctx, key, storage.ReadOptions{})
			return anvilhttp.StreamContent{}, storagehttp.ResponseError(err)
		}), nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest("GET", "/file", nil))
	if !opened || response.Code != 404 || disk.Stats().Active != 0 {
		t.Fatal("deferred application read did not return a clean 404")
	}
}

// storage.md: "disk shutdown ... map to a retryable 503 unavailable response,
// not 500" and ResponseError is for "an application-level storage or attachment
// read". A closed attachment manager reports fault.Closed from its admission.
func TestResponseErrorMapsAClosedAttachmentManagerToUnavailable(t *testing.T) {
	cause := fmt.Errorf("attachment read: %w", fault.Closed)
	if got := storagehttp.ResponseError(cause); !errors.Is(got, anvilhttp.Unavailable) {
		t.Errorf("closed manager mapped to %v, want a retryable 503", got)
	}
}
