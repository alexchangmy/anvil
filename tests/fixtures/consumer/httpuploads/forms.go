// Package httpuploads exercises generated multipart input from an independent
// consumer. Domain services receive concrete values and request-owned files.
package httpuploads

import (
	"context"
	"io"

	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/validation"
	"github.com/alexchangmy/anvil/value"
)

// doc-example:begin multipart-input
type Gallery []anvilhttp.UploadedFile

type Settings struct {
	Caption string                                 `json:"caption"`
	Note    value.Optional[value.Nullable[string]] `json:"note,omitzero"`
}

//anvil:multipart http=body
type ProfileInput struct {
	Title      value.Optional[string]
	Attachment anvilhttp.UploadedFile `form:"document"`
	Photos     Gallery
	Tags       []string                 `form:"tags[]"`
	Settings   value.Optional[Settings] `form:",json"`
}

// doc-example:end multipart-input

// doc-example:begin upload-service

//anvil:dto http=response
type UploadReply struct {
	Name         string `json:"name"`
	Bytes        int64  `json:"bytes"`
	DetectedType string `json:"detected_type"`
}

// Service owns the domain operation. Transport decoding, file validation and
// temporary-file cleanup stay inside Anvil's endpoint lifecycle.
type Service interface {
	Save(context.Context, ProfileInput) (UploadReply, error)
}

// doc-example:end upload-service

// doc-example:begin multipart-endpoint
func Router(directory string, service Service) (*anvilhttp.Router, error) {
	fields := ProfileInputValidationFields()
	rules := validation.All(
		validation.Rules(fields.Title, validation.Optional(validation.MaxLength[string](80))),
		validation.Rules(fields.Attachment,
			validation.FileMinSize[anvilhttp.UploadedFile](1),
			validation.FileMaxSize[anvilhttp.UploadedFile](1<<20),
			validation.FileContentTypes[anvilhttp.UploadedFile]("text/plain", "image/png"),
			validation.FileExtensions[anvilhttp.UploadedFile]("txt", "png"),
		),
		validation.Rules(fields.Photos, validation.Each[Gallery](validation.FileMaxSize[anvilhttp.UploadedFile](1<<20))),
	)
	route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "uploads.profile", Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath("/profile"))

	endpoint := anvilhttp.DefineEndpoint(route, anvilhttp.EmptyQuery(), ProfileInputBody(directory), UploadReplyResponse(201))
	endpoint = anvilhttp.ValidateBody(endpoint, rules)

	return anvilhttp.NewRouter(endpoint.Handle(func(ctx context.Context, input anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, ProfileInput]) (UploadReply, error) {
		return service.Save(ctx, input.Body)
	}))
}

// doc-example:end multipart-endpoint

// ReadContents tests the native streaming boundary. A storage adapter can use
// the same reader; this fixture consumes bytes without claiming persistence.
func ReadContents(ctx context.Context, file anvilhttp.UploadedFile) (int64, error) {
	reader, err := file.Open(ctx)
	if err != nil {
		return 0, err
	}
	defer reader.Close()
	return io.Copy(io.Discard, reader)
}
