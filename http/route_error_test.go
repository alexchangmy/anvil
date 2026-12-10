package http_test

import (
	"errors"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"testing"
)

func TestInvalidAdapterRegistrationPreservesCause(t *testing.T) {
	cause := errors.New("invalid adapter declaration")
	if _, err := anvilhttp.NewRouter(anvilhttp.InvalidRouteRegistration(cause)); !errors.Is(err, cause) {
		t.Fatalf("declaration cause lost: %v", err)
	}
	if _, err := anvilhttp.NewRouter(anvilhttp.InvalidRouteRegistration(nil)); err == nil {
		t.Fatal("nil declaration accepted")
	}
}
