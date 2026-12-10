package http_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alexchangmy/anvil/clock"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

func TestMFARequestContractsRejectInvalidInputsBeforeHandlers(t *testing.T) {
	const pending = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	for _, kind := range []string{"totp", "recovery"} {
		t.Run(kind, func(t *testing.T) {
			calls := 0
			route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "mfa.input", Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath("/mfa"))
			var registration anvilhttp.RouteRegistration
			check := func(input any, challenge, code string) error {
				calls++
				if challenge != pending || code == "" {
					t.Error("typed input lost")
				}
				encoded, err := json.Marshal(input)
				if err != nil || strings.Contains(string(encoded), pending) || strings.Contains(fmt.Sprintf("%#v", input), pending) {
					t.Error("input disclosed challenge", err)
				}
				return nil
			}
			code := "001234"
			if kind == "totp" {
				registration = anvilhttp.DefineEndpoint(route, anvilhttp.EmptyQuery(), anvilhttp.MFATOTPBody(), anvilhttp.EmptyResponse(204)).Handle(func(_ context.Context, input anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.MFATOTPRequest]) (anvilhttp.NoContent, error) {
					return anvilhttp.NoContent{}, check(input.Body, input.Body.Challenge.Secret().Reveal(), input.Body.Code.Secret().Reveal())
				})
			} else {
				code = "BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBA"
				registration = anvilhttp.DefineEndpoint(route, anvilhttp.EmptyQuery(), anvilhttp.MFARecoveryBody(), anvilhttp.EmptyResponse(204)).Handle(func(_ context.Context, input anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.MFARecoveryRequest]) (anvilhttp.NoContent, error) {
					return anvilhttp.NoContent{}, check(input.Body, input.Body.Challenge.Secret().Reveal(), input.Body.Code.Secret().Reveal())
				})
			}
			router := newAuthRouter(t, registration)
			valid := `{"challenge":"` + pending + `","code":"` + code + `"}`
			for _, body := range []string{valid, `{}`, `{"challenge":null,"code":"` + code + `"}`, `{"challenge":"` + pending + `"}`, `{"challenge":"bad","code":"` + code + `"}`, `{"challenge":"` + pending + `","code":null}`, `{"challenge":"` + pending + `","code":"bad"}`, `{"challenge":"` + pending + `","code":"` + code + `","code":"` + code + `"}`, `{"challenge":"` + pending + `","code":"` + code + `","extra":true}`} {
				request := httptest.NewRequest("POST", "https://app.test/mfa", strings.NewReader(body))
				request.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()
				router.ServeHTTP(w, request)
				want := 400
				if body == valid {
					want = 204
				}
				if w.Code != want {
					t.Fatal("unexpected MFA input status", w.Code, want)
				}
				if strings.Contains(w.Body.String(), pending) {
					t.Fatal("input failure disclosed credential")
				}
			}
			if calls != 1 {
				t.Fatal("invalid input reached handler", calls)
			}
			var value anvilhttp.MFAChallengeCredential
			if err := json.Unmarshal([]byte(`"`+pending+`"`), &value); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(`null`), &value); err == nil || !value.Secret().IsZero() {
				t.Fatal("invalid input retained credential")
			}
		})
	}
}

func TestMFAResponseDescriptorsRequireSecurePostContract(t *testing.T) {
	for _, method := range []anvilhttp.Method{anvilhttp.GET, anvilhttp.HEAD, anvilhttp.PUT, anvilhttp.DELETE} {
		route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "mfa.disclosure", Method: method, Access: anvilhttp.Public}, anvilhttp.StaticPath("/mfa"))
		enrollment := anvilhttp.DefineEndpoint(route, anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.MFAEnrollmentResponse[authAccount](200, clock.System{}))
		recovery := anvilhttp.DefineEndpoint(route, anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.MFARecoveryResponse[authAccount](200))
		if anvilhttp.ValidateEndpoint(enrollment) == nil || anvilhttp.ValidateEndpoint(recovery) == nil {
			t.Fatal("disclosure method accepted", method)
		}
	}
	if anvilhttp.ValidateResponse(anvilhttp.MFAEnrollmentResponse[authAccount](200, nil)) == nil || anvilhttp.ValidateResponse(anvilhttp.MFARecoveryResponse[authAccount](204)) == nil {
		t.Fatal("invalid MFA response configuration")
	}
}
