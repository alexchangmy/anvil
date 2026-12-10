// Package httpsigned verifies typed temporary links and domain handlers.
// It is a framework acceptance fixture, not an application scaffold.
package httpsigned

import (
	"context"
	"net/http"
	"time"

	"anvil.test/consumer/httpdto"
	"anvil.test/consumer/httpkernel"
	"anvil.test/consumer/httpquery"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

type PreviewRequest = anvilhttp.Input[httpkernel.UserPath, httpquery.SearchInput, anvilhttp.NoBody]

var Preview = func() anvilhttp.Endpoint[httpkernel.UserPath, httpquery.SearchInput, anvilhttp.NoBody, httpdto.UserResponse] {
	previewShowRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "preview.show", Method: anvilhttp.GET, Access: anvilhttp.Public}, httpkernel.UserPathDescriptor())
	return anvilhttp.DefineEndpoint(
		previewShowRoute,
		httpquery.SearchInputDescriptor(),
		anvilhttp.EmptyBody(),
		httpdto.UserResponseResponse(200),
	)
}()
var Asset = anvilhttp.DefineRoute(
	anvilhttp.RouteSpec{ID: "preview.asset", Method: anvilhttp.GET, Access: anvilhttp.Public},
	httpkernel.AssetPathDescriptor(),
)

type Links struct {
	Preview anvilhttp.SignedEndpoint[httpkernel.UserPath, httpquery.SearchInput, anvilhttp.NoBody, httpdto.UserResponse]
	Asset   anvilhttp.SignedRoute[httpkernel.AssetPath]
}

func NewLinks(signer anvilhttp.URLSigner) (Links, error) {
	links := Links{Preview: anvilhttp.Signed(Preview, signer), Asset: anvilhttp.SignRoute(Asset, signer)}
	if err := anvilhttp.ValidateSigned(links.Preview); err != nil {
		return Links{}, err
	}
	if err := anvilhttp.ValidateSignedRoute(links.Asset); err != nil {
		return Links{}, err
	}
	return links, nil
}
func (links Links) PreviewURL(ctx context.Context, origin anvilhttp.Origin, path httpkernel.UserPath, query httpquery.SearchInput, expires time.Time) (string, error) {
	return links.Preview.URL(ctx, origin, path, query, expires)
}
func (links Links) AssetURL(ctx context.Context, origin anvilhttp.Origin, path httpkernel.AssetPath, expires time.Time) (string, error) {
	return anvilhttp.SignedRouteURL(links.Asset, ctx, origin, path, expires)
}

type Service interface {
	Preview(context.Context, PreviewRequest) (httpdto.UserResponse, error)
}

func (links Links) Handler(service Service, public anvilhttp.PublicURLConfig) (http.Handler, error) {
	router, err := anvilhttp.NewRouter(
		links.Preview.Handle(service.Preview), anvilhttp.HandleSignedRaw(links.Asset, func(w http.ResponseWriter, r *http.Request, path httpkernel.AssetPath) {
			// This fixture asserts path delivery, not a filesystem/storage adapter.
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = w.Write([]byte(path.File))
		}),
	)
	if err != nil {
		return nil, err
	}
	return anvilhttp.ApplyMiddleware(router, anvilhttp.PublicURLs(public))
}
