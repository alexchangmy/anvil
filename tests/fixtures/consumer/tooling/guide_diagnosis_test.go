package tooling_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	stdhttp "net/http"
	"net/netip"
	"strings"
	"testing"

	"anvil.test/consumer/configuredprofile"
	"anvil.test/consumer/outgoing"
	"github.com/alexchangmy/anvil/application"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/testkit"
	appstest "github.com/alexchangmy/anvil/testkit/application"
	"github.com/alexchangmy/anvil/testkit/dbassert"
	httptest "github.com/alexchangmy/anvil/testkit/http"
)

func logToTest(t testing.TB) application.Option {
	// doc-example:begin log-to-test
	logger := application.WithLogger(slog.New(dbassert.RepeatedStatements(t, testkit.LogHandler(t))))
	// doc-example:end log-to-test
	return logger
}

func showFailureText(settings application.Settings) application.Settings {
	settings.Services.Namespace.Environment = "testing"
	// doc-example:begin local-failure-text
	settings.HTTP.FailureText.Enabled = true // http.failure_text.enabled
	// doc-example:end local-failure-text
	return settings
}

func trustTestServer(builder *application.Builder) *application.Builder {
	// doc-example:begin trust-https-test-server
	builder.Use(anvilhttp.TrustedProxy(anvilhttp.TrustedProxyConfig{
		Proxies:       []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")},
		Headers:       []anvilhttp.ProxyHeader{anvilhttp.XForwardedForHeader()},
		OriginHeaders: []anvilhttp.ProxyOriginHeader{anvilhttp.XForwardedOriginHeaders()},
	}))
	// doc-example:end trust-https-test-server
	return builder
}

func TestHTTPSRequestIsSecureInTheApplication(t *testing.T) {
	route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "transport.secure", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/secure"))
	builder := trustTestServer(application.New(configuredprofile.Defaults(), logToTest(t)))
	app, err := builder.HTTP(func(application.Services) ([]anvilhttp.RouteRegistration, error) {
		return []anvilhttp.RouteRegistration{anvilhttp.HandleRaw(route, func(w stdhttp.ResponseWriter, r *stdhttp.Request, _ anvilhttp.NoPath) {
			if !anvilhttp.IsSecure(r) {
				w.WriteHeader(stdhttp.StatusTeapot)
			}
		})}, nil
	}).Build(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	client := appstest.RunHTTPS(t, app)
	response, err := client.Do(t.Context(), client.Get("/secure"))
	if err != nil {
		t.Fatal(err)
	}
	httptest.AssertStatus(t, response, 200)
}

func TestFailureTextStaysInTheRequestLog(t *testing.T) {
	const cause = "account directory is offline"
	var records bytes.Buffer
	// The application stops with the subtest, so its records are complete after it.
	t.Run("request", func(t *testing.T) {
		app, err := application.New(showFailureText(configuredprofile.Defaults()), application.WithLogger(slog.New(slog.NewJSONHandler(&records, nil)))).
			HTTP(func(application.Services) ([]anvilhttp.RouteRegistration, error) {
				return []anvilhttp.RouteRegistration{createAccount().Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, outgoing.CreateAccount]) (outgoing.AccountReceipt, error) {
					return outgoing.AccountReceipt{}, errors.New(cause)
				})}, nil
			}).Build(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		client := httptest.Connect(t, appstest.RunHTTP(t, app))
		request, err := httptest.JSON(t.Context(), client.Post("/accounts"), outgoing.CreateAccountJSON(), outgoing.CreateAccount{Name: "Ada"})
		if err != nil {
			t.Fatal(err)
		}
		response, err := client.Do(t.Context(), request)
		if err != nil {
			t.Fatal(err)
		}
		httptest.AssertStatus(t, response, 500)
		if body, err := response.Text(); err != nil || strings.Contains(body, cause) {
			t.Fatal("the response carries the cause", body, err)
		}
	})
	if !strings.Contains(records.String(), cause) {
		t.Fatal("the request log lacks the cause", records.String())
	}
}
