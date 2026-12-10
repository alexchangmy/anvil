// Package httpstreams verifies unseekable exports from an independent consumer.
package httpstreams

import (
	"context"
	"errors"
	"io"

	"anvil.test/consumer/httpkernel"
	"anvil.test/consumer/models"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
)

type Request = anvilhttp.Input[httpkernel.UserPath, anvilhttp.NoQuery, anvilhttp.NoBody]

var Export = func() anvilhttp.Endpoint[httpkernel.UserPath, anvilhttp.NoQuery, anvilhttp.NoBody, anvilhttp.Stream] {
	reportsExportRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "reports.export", Method: anvilhttp.GET, Access: anvilhttp.Public}, httpkernel.UserPathDescriptor())
	return anvilhttp.DefineEndpoint(
		reportsExportRoute,
		anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.StreamResponse("text/csv; charset=utf-8"),
	)
}()

// Reports checks domain access before returning the reader. Its reads honor ctx.
// The source owns cleanup until return, then Anvil closes the returned body.
type Reports interface {
	Open(context.Context, model.ID[models.User]) (io.ReadCloser, error)
}

func Router(reports Reports) (*anvilhttp.Router, error) {
	if reports == nil {
		return nil, errors.New("report router requires a service")
	}
	return anvilhttp.NewRouter(Export.Handle(func(ctx context.Context, input Request) (anvilhttp.Stream, error) {
		stream := anvilhttp.StreamFrom(func(ctx context.Context) (anvilhttp.StreamContent, error) {
			body, err := reports.Open(ctx, input.Path.User)
			return anvilhttp.StreamContent{Body: body, Name: "report.csv", MediaType: "text/csv; charset=utf-8"}, err
		})
		return stream.WithName("report.csv"), nil
	}))
}
