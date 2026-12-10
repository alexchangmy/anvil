package httpuploads

import (
	"time"

	anvilhttp "github.com/alexchangmy/anvil/http"
)

func uploadEndpoint(route anvilhttp.Route[anvilhttp.NoPath], body anvilhttp.Body[ProfileInput]) anvilhttp.Endpoint[anvilhttp.NoPath, anvilhttp.NoQuery, ProfileInput, anvilhttp.NoContent] {
	// doc-example:begin http-endpoints-6
	limits := anvilhttp.DefaultEndpointLimits()
	limits.Multipart.Bytes, limits.Multipart.FileBytes = 520<<20, 512<<20

	upload := anvilhttp.DefineEndpoint(
		route, anvilhttp.EmptyQuery(), body, anvilhttp.EmptyResponse(204),
		anvilhttp.Limits(limits), // Allow multipart overhead beyond the 512 MiB file.
		anvilhttp.BodyLimit(520<<20),
		anvilhttp.Timeout(10*time.Minute),
	)
	// doc-example:end http-endpoints-6
	return upload
}
