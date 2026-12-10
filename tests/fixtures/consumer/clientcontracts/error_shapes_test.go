package clientcontracts

import (
	"net/http/httptest"
	"testing"

	anvilhttp "github.com/alexchangmy/anvil/http"
)

func TestQueueErrorShape(t *testing.T) {
	router, err := anvilhttp.NewRouter(queueRegistration(anvilhttp.DefineScope("/api", "api")))
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest("GET", "/api/queues/probe", nil))
	if response.Code != 409 || response.Body.String() != `{"reason":"queue_busy"}` {
		t.Fatalf("got %d %q", response.Code, response.Body.String())
	}
}
