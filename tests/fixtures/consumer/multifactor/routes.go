package multifactor

import (
	"context"

	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/auth/mfa"
	"github.com/alexchangmy/anvil/auth/session"
	"github.com/alexchangmy/anvil/auth/token"
	"github.com/alexchangmy/anvil/clock"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
)

type Browser = anvilhttp.BrowserSessions[Account, model.ID[Account]]
type PasswordVerifier func(context.Context, PasswordCredentials) (auth.PasswordResult[Account, model.ID[Account]], error)
type EnrollmentInput = anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, EnrollmentRequest]
type ConfirmationInput = anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, ConfirmationRequest]
type RegenerationInput = anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, RegenerationRequest]
type TOTPInput = anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, TOTPRequest]
type RecoveryInput = anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, RecoveryRequest]
type TokenTOTPInput = anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.MFATOTPRequest]
type TokenRecoveryInput = anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.MFARecoveryRequest]
type IssuedToken = token.Issued[Account, model.ID[Account]]

// MFARoutes demonstrates framework-owned disclosure and cookie staging. Public
// challenge routes verify the submitted password or pending credential explicitly;
// ordinary guarded endpoints cannot accept PendingMFA. Add application ingress
// rate limiting before this router; factor verification also uses its own throttle.
func MFARoutes(factors *Factors, browser *Browser, tokens *Tokens, source clock.Clock, verify PasswordVerifier) (*anvilhttp.Router, error) {
	route := func(id anvilhttp.RouteID, path string) anvilhttp.Route[anvilhttp.NoPath] {
		return anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: id, Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath(path))
	}

	enrollEndpointRoute := route("mfa.enroll", "/mfa/enroll")
	enrollEndpoint := anvilhttp.DefineEndpoint(enrollEndpointRoute, anvilhttp.EmptyQuery(), EnrollmentBody(), anvilhttp.MFAEnrollmentResponse[Account](201, source))

	enroll := anvilhttp.ConfigureEndpoint(enrollEndpoint, anvilhttp.Use(browser.Middleware())).Handle(func(ctx context.Context, input EnrollmentInput) (mfa.Enrollment[Account], error) {
		password, err := verify(ctx, input.Body.Credentials)
		if err != nil {
			return mfa.Enrollment[Account]{}, err
		}
		return factors.Enroll(ctx, password)
	})

	confirmEndpointRoute := route("mfa.confirm", "/mfa/confirm")
	confirmEndpoint := anvilhttp.DefineEndpoint(confirmEndpointRoute, anvilhttp.EmptyQuery(), ConfirmationBody(), anvilhttp.MFARecoveryResponse[Account](200))

	confirm := anvilhttp.ConfigureEndpoint(confirmEndpoint, anvilhttp.Use(browser.Middleware())).Handle(func(ctx context.Context, input ConfirmationInput) (mfa.RecoveryCodes[Account], error) {
		password, err := verify(ctx, input.Body.Credentials)
		if err != nil {
			return mfa.RecoveryCodes[Account]{}, err
		}
		return factors.Confirm(ctx, password, input.Body.EnrollmentID, input.Body.Code)
	})

	regenerateEndpointRoute := route("mfa.regenerate", "/mfa/recovery")
	regenerateEndpoint := anvilhttp.DefineEndpoint(regenerateEndpointRoute, anvilhttp.EmptyQuery(), RegenerationBody(), anvilhttp.MFARecoveryResponse[Account](200))

	regenerate := anvilhttp.ConfigureEndpoint(regenerateEndpoint, anvilhttp.Use(browser.Middleware())).Handle(func(ctx context.Context, input RegenerationInput) (mfa.RecoveryCodes[Account], error) {
		password, err := verify(ctx, input.Body.Credentials)
		if err != nil {
			return mfa.RecoveryCodes[Account]{}, err
		}
		response, err := mfa.TOTPResponse(input.Body.Code)
		if err != nil {
			return mfa.RecoveryCodes[Account]{}, err
		}
		return factors.RegenerateRecovery(ctx, password, response)
	})

	webTOTPEndpointRoute := route("mfa.web.totp", "/mfa/web/totp")
	webTOTPEndpoint := anvilhttp.DefineEndpoint(webTOTPEndpointRoute, anvilhttp.EmptyQuery(), TOTPBody(), anvilhttp.EmptyResponse(204))

	webTOTP := anvilhttp.ConfigureEndpoint(webTOTPEndpoint, anvilhttp.Use(browser.Middleware())).Handle(func(ctx context.Context, input TOTPInput) (anvilhttp.NoContent, error) {
		response, err := mfa.TOTPResponse(input.Body.Code)
		if err != nil {
			return anvilhttp.NoContent{}, err
		}
		factor, err := factors.Verifier(response)
		if err != nil {
			return anvilhttp.NoContent{}, err
		}
		_, err = browser.CompleteMFA(ctx, factor, session.IssueOptions{})
		return anvilhttp.NoContent{}, err
	})

	webRecoveryEndpointRoute := route("mfa.web.recovery", "/mfa/web/recovery")
	webRecoveryEndpoint := anvilhttp.DefineEndpoint(webRecoveryEndpointRoute, anvilhttp.EmptyQuery(), RecoveryBody(), anvilhttp.EmptyResponse(204))

	webRecovery := anvilhttp.ConfigureEndpoint(webRecoveryEndpoint, anvilhttp.Use(browser.Middleware())).Handle(func(ctx context.Context, input RecoveryInput) (anvilhttp.NoContent, error) {
		response, err := mfa.RecoveryResponse(input.Body.Code)
		if err != nil {
			return anvilhttp.NoContent{}, err
		}
		factor, err := factors.Verifier(response)
		if err != nil {
			return anvilhttp.NoContent{}, err
		}
		_, err = browser.CompleteMFA(ctx, factor, session.IssueOptions{})
		return anvilhttp.NoContent{}, err
	})

	tokenResponse := anvilhttp.TokenResponse[Account, model.ID[Account]](200, source)

	apiTOTPRoute := route("mfa.api.totp", "/mfa/api/totp")

	apiTOTP := anvilhttp.DefineEndpoint(apiTOTPRoute, anvilhttp.EmptyQuery(), anvilhttp.MFATOTPBody(), tokenResponse).Handle(func(ctx context.Context, input TokenTOTPInput) (IssuedToken, error) {
		response, err := mfa.TOTPResponse(input.Body.Code)
		if err != nil {
			return IssuedToken{}, err
		}
		factor, err := factors.Verifier(response)
		if err != nil {
			return IssuedToken{}, err
		}
		return tokens.CompleteMFA(ctx, input.Body.Challenge.Secret(), factor, token.IssueOptions[Account]{Name: "API", Refresh: true})
	})

	apiRecoveryRoute := route("mfa.api.recovery", "/mfa/api/recovery")

	apiRecovery := anvilhttp.DefineEndpoint(apiRecoveryRoute, anvilhttp.EmptyQuery(), anvilhttp.MFARecoveryBody(), tokenResponse).Handle(func(ctx context.Context, input TokenRecoveryInput) (IssuedToken, error) {
		response, err := mfa.RecoveryResponse(input.Body.Code)
		if err != nil {
			return IssuedToken{}, err
		}
		factor, err := factors.Verifier(response)
		if err != nil {
			return IssuedToken{}, err
		}
		return tokens.CompleteMFA(ctx, input.Body.Challenge.Secret(), factor, token.IssueOptions[Account]{Name: "API", Refresh: true})
	})

	return anvilhttp.NewRouter(enroll, confirm, regenerate, webTOTP, webRecovery, apiTOTP, apiRecovery)
}
