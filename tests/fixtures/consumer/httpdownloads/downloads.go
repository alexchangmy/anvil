// Package httpdownloads verifies a thin typed document endpoint in a separate
// consumer module. The framework owns transfer mechanics and resource cleanup.
package httpdownloads

import (
	"context"
	"errors"
	"os"

	"anvil.test/consumer/httpkernel"
	"anvil.test/consumer/models"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
)

type Request = anvilhttp.Input[httpkernel.UserPath, anvilhttp.NoQuery, anvilhttp.NoBody]

var Show = func() anvilhttp.Endpoint[httpkernel.UserPath, anvilhttp.NoQuery, anvilhttp.NoBody, anvilhttp.Download] {
	documentsShowRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "documents.show", Method: anvilhttp.GET, Access: anvilhttp.Public}, httpkernel.UserPathDescriptor())
	return anvilhttp.DefineEndpoint(
		documentsShowRoute,
		anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.DownloadResponse("application/pdf", "text/plain; charset=utf-8"),
	)
}()

// Document is domain-owned metadata. Path comes from a trusted domain lookup;
// display names cannot select the filesystem object opened by Anvil.
type Document struct {
	Path      string
	Name      string
	MediaType anvilhttp.MediaType
	EntityTag anvilhttp.EntityTag
}
type Documents interface {
	File(context.Context, model.ID[models.User]) (Document, error)
}

func Router(root *os.Root, documents Documents) (*anvilhttp.Router, error) {
	if root == nil || documents == nil {
		return nil, errors.New("document router requires a root and service")
	}
	return anvilhttp.NewRouter(Show.Handle(func(ctx context.Context, input Request) (anvilhttp.Download, error) {
		document, err := documents.File(ctx, input.Path.User)
		if err != nil {
			return anvilhttp.Download{}, err
		}
		download := anvilhttp.LocalDownload(root, document.Path)
		return download.WithName(document.Name).WithMediaType(document.MediaType).WithEntityTag(document.EntityTag), nil
	}))
}
