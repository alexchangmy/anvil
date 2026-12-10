package configuredprofile

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	stdhttp "net/http"
	"strings"
	"testing"
	"time"

	"anvil.test/consumer/localization"
	"github.com/alexchangmy/anvil/application"
	"github.com/alexchangmy/anvil/foundation"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/i18n"
	"github.com/alexchangmy/anvil/validation"
)

func TestConfiguredLocaleAutomaticallyPresentsValidation(t *testing.T) {
	settings := Defaults()
	settings.Features.Locales.Enabled = true
	settings.Features.Locales.Locales = []i18n.LocaleID{"en", "ms"}
	app, err := application.New(settings, quiet()).Features(func(application.Services) (application.FeatureDeclarations, error) {
		return application.FeatureDeclarations{Catalog: map[i18n.LocaleID]map[i18n.MessageKey]i18n.Template{"ms": {"validation.non_blank": {Text: "{{attribute}} diperlukan."}, "http.error.validation_failed": {Text: "Pengesahan gagal"}}}}, nil
	}).HTTP(func(application.Services) ([]anvilhttp.RouteRegistration, error) {
		localeNameRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "locale.name", Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath("/name"))
		endpoint := anvilhttp.DefineEndpoint(localeNameRoute, anvilhttp.EmptyQuery(), anvilhttp.JSONBody(localization.WelcomeArgsJSON()), anvilhttp.EmptyResponse(204))
		endpoint = anvilhttp.ValidateBody(endpoint, validation.Rules(validation.WithLabel(localization.WelcomeArgsValidationFields().Name, "Nama"), validation.NonBlank[string]()))

		return []anvilhttp.RouteRegistration{endpoint.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, localization.WelcomeArgs]) (anvilhttp.NoContent, error) {
			return anvilhttp.NoContent{}, nil
		})}, nil
	}).Build(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- app.Run(ctx, foundation.HTTP) }()
	t.Cleanup(func() {
		cancel()
		stop(t, app)
		select {
		case err := <-done:
			if err != nil && !errors.Is(err, context.Canceled) {
				t.Error(err)
			}
		case <-time.After(5 * time.Second):
			t.Error("kernel retained ownership")
		}
	})
	address, err := app.HTTPReady(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	transport := stdhttp.DefaultTransport.(*stdhttp.Transport).Clone()
	t.Cleanup(transport.CloseIdleConnections)
	client := &stdhttp.Client{Transport: transport, Timeout: 5 * time.Second}
	for _, tc := range []struct {
		body   string
		status int
	}{{`{"name":""}`, 422}, {`{"name":"valid"}`, 204}} {
		request, err := stdhttp.NewRequestWithContext(t.Context(), "POST", "http://"+address+"/name", strings.NewReader(tc.body))
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Accept-Language", "ms")
		response, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		body, readErr := io.ReadAll(io.LimitReader(response.Body, 8192))
		closeErr := response.Body.Close()
		if readErr != nil || closeErr != nil {
			t.Fatal(readErr, closeErr)
		}
		if response.StatusCode != tc.status {
			t.Fatal(response.StatusCode, string(body))
		}
		if tc.status == 422 {
			var failure anvilhttp.ErrorResponse
			if err := json.Unmarshal(body, &failure); err != nil {
				t.Fatal(err)
			}
			if failure.Message != "Pengesahan gagal" || len(failure.Issues) != 1 || failure.Issues[0].Message != "Nama diperlukan." || response.Header.Get("Content-Language") != "ms" {
				t.Fatal(failure, response.Header)
			}
		}
	}
}
