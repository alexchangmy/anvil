package clientcontracts

import (
	"context"

	"anvil.test/consumer/localization"
	"github.com/alexchangmy/anvil/contract"
	"github.com/alexchangmy/anvil/decimal"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/validation"
)

// Exercise generated typed message arguments on a browser-supported rule. Tiny
// fractions must retain the English fallback if Intl would round their scale.
func pluralValidationRoutes() ([]anvilhttp.RouteRegistration, error) {
	var routes []anvilhttp.RouteRegistration
	for _, item := range []struct{ name, number string }{
		{"boundary", "0.00000000000000000001"},
		{"tiny", "0.000000000000000000001"},
		{"negative", "-0.000000000000000000001"},
	} {
		count, err := decimal.Parse(item.number)
		if err != nil {
			return nil, err
		}
		route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: anvilhttp.RouteID("plural." + item.name), Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath("/plural/"+item.name))

		endpoint := anvilhttp.DefineEndpoint(route, anvilhttp.EmptyQuery(), anvilhttp.JSONBody(contract.StringJSON[string]()), anvilhttp.JSONResponse(200, contract.StringJSON[string]()))
		endpoint = anvilhttp.ValidateBody(endpoint, validation.WithTranslation(
			validation.WithMessage(validation.NonBlank[string](), "Enter a value."), localization.CartArgsMessage(), localization.CartArgs{Name: "Value", Count: count},
		))

		routes = append(routes, endpoint.Handle(func(_ context.Context, input anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, string]) (string, error) {
			return input.Body, nil
		}))
	}
	return routes, nil
}
