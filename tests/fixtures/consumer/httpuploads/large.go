package httpuploads

import (
	"context"

	anvilhttp "github.com/alexchangmy/anvil/http"
)

// VideoInput is a one-file multipart transport contract.
type VideoInput struct{ File anvilhttp.UploadedFile }

// VideoService retains domain publication and transaction ownership.
type VideoService interface {
	Store(context.Context, anvilhttp.UploadedFile) error
}

// doc-example:begin admitted-upload
// LargeRouter validates the request directory without claiming it.
// The framework server owns the claim and close. An application shutdown hook
// may also close the returned pool after HTTP drain.
func LargeRouter(settings anvilhttp.UploadSettings, service VideoService) (*anvilhttp.Router, *anvilhttp.UploadPool, error) {
	if err := settings.Validate(); err != nil {
		return nil, nil, err
	}
	pool, err := anvilhttp.NewUploadPool(settings.Request)
	if err != nil {
		return nil, nil, err
	}
	form := anvilhttp.MultipartAdmission(anvilhttp.DefineMultipart(
		anvilhttp.FilePart("video", func(input *VideoInput) *anvilhttp.UploadedFile { return &input.File }),
	), pool)
	limits := anvilhttp.DefaultEndpointLimits()
	limits.Multipart.Bytes, limits.Multipart.FileBytes = settings.BodyBytes, settings.FileBytes
	limits.Multipart.Files, limits.Multipart.Parts, limits.Multipart.Readers = 1, 1, 1
	route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "videos.store", Method: anvilhttp.POST, Access: anvilhttp.Public},
		anvilhttp.StaticPath("/attachments/video"), anvilhttp.BodyLimit(settings.BodyBytes), anvilhttp.Timeout(settings.Timeout))
	endpoint := anvilhttp.DefineEndpoint(route, anvilhttp.EmptyQuery(), anvilhttp.MultipartBody(form),
		anvilhttp.EmptyResponse(204), anvilhttp.Limits(limits))
	router, err := anvilhttp.NewRouter(endpoint.Handle(func(ctx context.Context, input anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, VideoInput]) (anvilhttp.NoContent, error) {
		return anvilhttp.NoContent{}, service.Store(ctx, input.Body.File)
	}))
	if err != nil {
		_ = pool.Close()
		return nil, nil, err
	}
	return router, pool, nil
}

// doc-example:end admitted-upload
