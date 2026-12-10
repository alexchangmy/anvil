package requestflow

import (
	"context"

	"github.com/alexchangmy/anvil/auth"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/validation"
	"github.com/alexchangmy/anvil/value"
)

// doc-example:begin form-endpoint
func formEndpoint(access anvilhttp.Access) anvilhttp.Endpoint[anvilhttp.NoPath, Search, Submission, Reply] {
	route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "forms.submit", Method: anvilhttp.POST, Access: access}, anvilhttp.StaticPath("/form"))
	search := anvilhttp.DefineQuery(anvilhttp.OptionalQueryParam("name", anvilhttp.StringQuery[string](), func(q *Search) *value.Optional[string] { return &q.Name }))
	form := anvilhttp.DefineEndpoint(route, search, anvilhttp.FormBody(SubmissionDescriptor()), ReplyResponse(201))
	fields := SubmissionValidationFields()
	return anvilhttp.ValidateBody(form,
		validation.Rules(fields.Name, NameRules),
		validation.Rules(fields.Title, validation.Required(validation.MinLength[string](2))),
		validation.Rules(fields.Blocked, validation.Absent[string]()),
	)
}

// doc-example:end form-endpoint

// doc-example:begin forms-request-lifecycle-2
func preparedSubmission(authorizeSubmission func(context.Context, Submission) error) anvilhttp.Endpoint[anvilhttp.NoPath, Search, Submission, Reply] {
	form := formEndpoint(anvilhttp.Public)
	form = anvilhttp.PrepareEndpoint(form, Prepare)
	form = anvilhttp.AuthorizeEndpoint(form, func(ctx context.Context, input Request) error {
		return authorizeSubmission(ctx, input.Body)
	})
	return form
}

// doc-example:end forms-request-lifecycle-2

func authorizedSubmission(binding anvilhttp.GuardBinding[Account], scopes auth.AccessScopes[Account], accountPolicy func(context.Context, Account, Submission) error) anvilhttp.AuthenticatedEndpoint[anvilhttp.NoPath, Search, Submission, Account, Reply] {
	// doc-example:begin forms-request-lifecycle-3
	form := formEndpoint(anvilhttp.Guarded)
	prepared := anvilhttp.PrepareEndpoint(form, Prepare)
	secured := anvilhttp.Authenticated(prepared, binding, anvilhttp.AllOf(anvilhttp.Scopes(scopes)))
	secured = anvilhttp.AuthorizeActor(secured, func(ctx context.Context, actor Account, input Request) error {
		return accountPolicy(ctx, actor, input.Body)
	})
	// doc-example:end forms-request-lifecycle-3
	return secured
}
