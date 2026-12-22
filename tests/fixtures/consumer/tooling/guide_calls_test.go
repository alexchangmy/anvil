package tooling_test

import (
	"context"
	"testing"

	"anvil.test/consumer/outgoing"
	anvilhttp "github.com/alexchangmy/anvil/http"
	httptest "github.com/alexchangmy/anvil/testkit/http"
	"github.com/alexchangmy/anvil/validation"
)

// doc-example:begin typed-call-endpoint
var accountNameTaken = anvilhttp.DefineError("account_name_taken", 409, "Account name is taken")

// createAccount declares the endpoint once; the route and the test share it.
func createAccount() anvilhttp.Endpoint[anvilhttp.NoPath, anvilhttp.NoQuery, outgoing.CreateAccount, outgoing.AccountReceipt] {
	route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "accounts.register", Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath("/accounts"))
	endpoint := anvilhttp.DefineEndpoint(route, anvilhttp.EmptyQuery(), outgoing.CreateAccountBody(), outgoing.AccountReceiptResponse(201), anvilhttp.Errors(accountNameTaken))
	return anvilhttp.ValidateBody(endpoint, validation.Rules(outgoing.CreateAccountValidationFields().Name, validation.NonBlank[string]()))
}

// doc-example:end typed-call-endpoint

func TestTypedEndpointCalls(t *testing.T) {
	register := createAccount()
	router, err := anvilhttp.NewRouter(register.Handle(func(_ context.Context, input anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, outgoing.CreateAccount]) (outgoing.AccountReceipt, error) {
		if input.Body.Name == "Grace" {
			return outgoing.AccountReceipt{}, accountNameTaken
		}
		return outgoing.AccountReceipt{ID: 7, Name: input.Body.Name}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	client := httptest.New(t, router)
	// doc-example:begin typed-calls
	input := func(name string) anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, outgoing.CreateAccount] {
		return anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, outgoing.CreateAccount]{Body: outgoing.CreateAccount{Name: name}}
	}
	endpoint := createAccount()
	receipt, _ := httptest.Call(t, client, endpoint, input("Ada"))
	if receipt.Name != "Ada" {
		t.Fatal("unexpected receipt", receipt)
	}
	httptest.CallError(t, client, endpoint, input("Grace"), accountNameTaken)
	httptest.CallError(t, client, endpoint, input(" "), anvilhttp.ValidationFailed)
	// doc-example:end typed-calls
}
