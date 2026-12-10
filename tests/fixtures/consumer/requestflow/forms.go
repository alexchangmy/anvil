// Package requestflow demonstrates typed forms and request preparation using
// the same value rules as JSON, query and multipart input.
package requestflow

import (
	"context"
	"strings"

	"github.com/alexchangmy/anvil/auth"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/validation"
	"github.com/alexchangmy/anvil/value"
)

// doc-example:begin submission-form

//anvil:form
type Submission struct {
	Name    string                 `form:"name"`
	Title   value.Optional[string] `form:"title"`
	Blocked value.Optional[string] `form:"blocked"`
	Tags    []string               `form:"tags[]"`
}

// doc-example:end submission-form

//anvil:dto http=body
type JSONSubmission struct {
	Name string `json:"name"`
}

//anvil:multipart http=body
type MultipartSubmission struct {
	Name string `form:"name"`
}

// doc-example:begin submission-contracts

//anvil:dto http=response
type Reply struct {
	Name  string   `json:"name"`
	Title string   `json:"title"`
	Query string   `json:"query"`
	Tags  []string `json:"tags,omitzero"`
}

// The URL query uses its own typed value, even where a wire name matches a body field.
type Search struct{ Name value.Optional[string] }
type Request = anvilhttp.Input[anvilhttp.NoPath, Search, Submission]

var NameRules = validation.All(validation.NonBlank[string](), validation.MinLength[string](2), validation.MaxLength[string](40))

// doc-example:end submission-contracts

func submissionEndpoint(access anvilhttp.Access) anvilhttp.Endpoint[anvilhttp.NoPath, Search, Submission, Reply] {
	form := formEndpoint(access)
	limits := anvilhttp.DefaultEndpointLimits()
	// Deliberately tiny unused JSON-body allowance proves form budget independence.
	limits.Body.Bytes = 1
	limits.Form = anvilhttp.QueryLimits{Bytes: 512, Pairs: 16, Issues: 4}
	return anvilhttp.ConfigureEndpoint(form, anvilhttp.Limits(limits))
}

// doc-example:begin prepare-submission
func Prepare(_ context.Context, input Request) (Search, Submission, error) {
	body := input.Body
	body.Name = strings.TrimSpace(body.Name)
	if !body.Title.IsSet() {
		body.Title = value.Set("Member")
	}
	return input.Query, body, nil
}

// doc-example:end prepare-submission

var Submit = func() anvilhttp.Endpoint[anvilhttp.NoPath, Search, Submission, Reply] {
	formsSubmitEndpoint := submissionEndpoint(anvilhttp.Public)
	formsSubmitEndpoint = anvilhttp.PrepareEndpoint(formsSubmitEndpoint, Prepare)

	return anvilhttp.AuthorizeEndpoint(formsSubmitEndpoint, func(_ context.Context, input Request) error {
		if input.Body.Name == "denied" {
			return anvilhttp.Forbidden
		}
		return nil
	})
}()

func Handle(_ context.Context, input Request) (Reply, error) {
	title, _ := input.Body.Title.Get()
	query, _ := input.Query.Name.Get()
	return Reply{Name: input.Body.Name, Title: title, Query: query, Tags: input.Body.Tags}, nil
}

// Named guards select concrete models at assembly. Different actors retain
// different callback signatures; no actor is obtained through context casts.
// doc-example:begin submission-actor
type Account struct {
	ID      int64
	Enabled bool
}

// doc-example:end submission-actor

var SubmissionWrite = auth.DefineAccessScope[Account]("forms.submit")

func AccountEndpoint(binding anvilhttp.GuardBinding[Account]) anvilhttp.AuthenticatedEndpoint[anvilhttp.NoPath, Search, Submission, Account, Reply] {
	formsSubmitEndpoint := submissionEndpoint(anvilhttp.Guarded)
	scopes, err := auth.NewAccessScopes(SubmissionWrite)
	if err != nil {
		formsSubmitEndpoint = anvilhttp.ConfigureEndpoint(formsSubmitEndpoint, anvilhttp.InvalidEndpointOption(err))
	}
	guardFormsSubmit := anvilhttp.Authenticated(formsSubmitEndpoint, binding, anvilhttp.AllOf(anvilhttp.Scopes(scopes)))

	guardFormsSubmit = anvilhttp.PrepareAuthenticated(guardFormsSubmit, Prepare)

	return anvilhttp.AuthorizeActor(guardFormsSubmit, func(_ context.Context, actor Account, input Request) error {
		if !actor.Enabled || input.Body.Name == "denied" {
			return anvilhttp.Forbidden
		}
		return nil
	})
}
func GuestEndpoint(binding anvilhttp.GuardBinding[Account]) anvilhttp.OptionalAuthenticationEndpoint[anvilhttp.NoPath, Search, Submission, Account, Reply] {
	formsSubmitEndpoint := submissionEndpoint(anvilhttp.Public)
	guardFormsSubmit := anvilhttp.OptionallyAuthenticated(formsSubmitEndpoint, binding)

	guardFormsSubmit = anvilhttp.PrepareOptional(guardFormsSubmit, Prepare)

	return anvilhttp.AuthorizeOptionalActor(guardFormsSubmit, func(_ context.Context, actor value.Optional[Account], input Request) error {
		if selected, ok := actor.Get(); ok && !selected.Enabled {
			return anvilhttp.Forbidden
		}
		return nil
	})
}

func RuleSourceRouter() (*anvilhttp.Router, error) {
	route := func(id anvilhttp.RouteID, path string, method anvilhttp.Method) anvilhttp.Route[anvilhttp.NoPath] {
		return anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: id, Method: method, Access: anvilhttp.Public}, anvilhttp.StaticPath(path))
	}

	jsonRoute := route("rules.json", "/json", anvilhttp.POST)
	json := anvilhttp.DefineEndpoint(jsonRoute, anvilhttp.EmptyQuery(), JSONSubmissionBody(), anvilhttp.EmptyResponse(204))

	json = anvilhttp.ValidateBody(json, validation.Rules(JSONSubmissionValidationFields().Name, NameRules))

	multiRoute := route("rules.multipart", "/multipart", anvilhttp.POST)
	multi := anvilhttp.DefineEndpoint(multiRoute, anvilhttp.EmptyQuery(), MultipartSubmissionBody(""), anvilhttp.EmptyResponse(204))

	multi = anvilhttp.ValidateBody(multi, validation.Rules(MultipartSubmissionValidationFields().Name, NameRules))

	queryRoute := route("rules.query", "/query", anvilhttp.GET)
	query := anvilhttp.DefineEndpoint(queryRoute, SubmissionDescriptor(), anvilhttp.EmptyBody(), anvilhttp.EmptyResponse(204))

	query = anvilhttp.ValidateQuery(query, validation.Rules(SubmissionValidationFields().Name, NameRules))

	formRoute := route("rules.form", "/form", anvilhttp.POST)
	form := anvilhttp.DefineEndpoint(formRoute, anvilhttp.EmptyQuery(), anvilhttp.FormBody(SubmissionDescriptor()), anvilhttp.EmptyResponse(204))

	form = anvilhttp.ValidateBody(form, validation.Rules(SubmissionValidationFields().Name, NameRules))

	return anvilhttp.NewRouter(
		json.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, JSONSubmission]) (anvilhttp.NoContent, error) {
			return anvilhttp.NoContent{}, nil
		}),
		multi.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, MultipartSubmission]) (anvilhttp.NoContent, error) {
			return anvilhttp.NoContent{}, nil
		}),
		query.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, Submission, anvilhttp.NoBody]) (anvilhttp.NoContent, error) {
			return anvilhttp.NoContent{}, nil
		}),
		form.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, Submission]) (anvilhttp.NoContent, error) {
			return anvilhttp.NoContent{}, nil
		}),
	)
}
