package httpuploads

import (
	"time"

	anvilhttp "github.com/alexchangmy/anvil/http"
)

func largeUploadEndpoint(route anvilhttp.Route[anvilhttp.NoPath], directory string) anvilhttp.Endpoint[anvilhttp.NoPath, anvilhttp.NoQuery, ProfileInput, anvilhttp.NoContent] {
	// doc-example:begin http-uploads-3

	limits := anvilhttp.DefaultEndpointLimits()
	limits.Multipart.Bytes, limits.Multipart.FileBytes = 520<<20, 512<<20
	upload := anvilhttp.DefineEndpoint(route, anvilhttp.EmptyQuery(), ProfileInputBody(directory), anvilhttp.EmptyResponse(204))
	upload = anvilhttp.ConfigureEndpoint(upload, anvilhttp.Limits(limits),
		anvilhttp.BodyLimit(520<<20), anvilhttp.Timeout(10*time.Minute))
	// doc-example:end http-uploads-3
	return upload
}
