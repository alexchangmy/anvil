// Package genericdto exercises reusable typed response contracts in an
// independently compiled consumer. Framework infrastructure stays out of DTOs.
package genericdto

import (
	"context"

	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/validation"
	"github.com/alexchangmy/anvil/value"
)

type User struct{}
type Project struct{}

//anvil:dto http=body
type UserDTO struct {
	ID       model.ID[User]                         `json:"id"`
	Name     string                                 `json:"name"`
	Note     value.Optional[value.Nullable[string]] `json:"note,omitzero"`
	Sequence int64                                  `json:"sequence"`
}

//anvil:dto
type ProjectDTO struct {
	ID    model.ID[Project] `json:"id"`
	Title string            `json:"title"`
}

// doc-example:begin generic-envelope

//anvil:dto
type Envelope[T any] struct {
	Data  T      `json:"data"`
	Trace string `json:"trace"`
}

// doc-example:end generic-envelope

//anvil:dto
type UserEnvelope struct {
	Data  UserDTO `json:"data"`
	Trace string  `json:"trace"`
}

//anvil:dto
type Combined struct {
	User    Envelope[UserDTO]    `json:"user"`
	Project Envelope[ProjectDTO] `json:"project"`
}

var Echo = func() anvilhttp.Endpoint[anvilhttp.NoPath, anvilhttp.NoQuery, UserDTO, Envelope[UserDTO]] {
	genericEchoRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "generic.echo", Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath("/generic/echo"))
	return anvilhttp.DefineEndpoint(
		genericEchoRoute,
		anvilhttp.EmptyQuery(), UserDTOBody(), anvilhttp.JSONResponse(200, EnvelopeJSON(UserDTOJSON())),
	)
}()

var ShowProject = func() anvilhttp.Endpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, Envelope[ProjectDTO]] {
	genericProjectRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "generic.project", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/generic/project"))
	return anvilhttp.DefineEndpoint(
		genericProjectRoute,
		anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.JSONResponse(200, EnvelopeJSON(ProjectDTOJSON())),
	)
}()

type EchoInput = anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, UserDTO]

func HandleEcho(_ context.Context, input EchoInput) (Envelope[UserDTO], error) {
	return Envelope[UserDTO]{Data: input.Body, Trace: "fixture"}, nil
}

func HandleProject(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (Envelope[ProjectDTO], error) {
	id, err := model.ParseID[Project]("0193fd8c-2075-7000-8000-000000000002")
	return Envelope[ProjectDTO]{Data: ProjectDTO{ID: id, Title: "Typed project"}, Trace: "fixture"}, err
}

func Router() (*anvilhttp.Router, error) {
	return anvilhttp.NewRouter(Echo.Handle(HandleEcho), ShowProject.Handle(HandleProject))
}

func DisplayName(in Envelope[UserDTO]) string { return in.Data.Name }

func ValidateUserEnvelope(rule validation.Rule[UserDTO]) validation.Rule[Envelope[UserDTO]] {
	return validation.Rules(EnvelopeValidationFields[UserDTO]().Data, rule)
}
