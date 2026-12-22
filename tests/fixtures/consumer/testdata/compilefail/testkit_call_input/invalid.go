package compilefail

import (
	"testing"

	"anvil.test/consumer/outgoing"
	anvilhttp "github.com/alexchangmy/anvil/http"
	httptest "github.com/alexchangmy/anvil/testkit/http"
)

func call(t *testing.T, client *httptest.Client, endpoint anvilhttp.Endpoint[anvilhttp.NoPath, anvilhttp.NoQuery, outgoing.CreateAccount, outgoing.AccountReceipt]) {
	// The response type is not a request body of this endpoint.
	httptest.Call(t, client, endpoint, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, outgoing.AccountReceipt]{})
}
