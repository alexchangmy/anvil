package httpkernel

import (
	"context"
	stdhttp "net/http"

	anvil "github.com/alexchangmy/anvil"
	"github.com/alexchangmy/anvil/foundation"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

func serve(ctx context.Context, handler stdhttp.Handler) error {
	// doc-example:begin http-kernel-1
	serverKey := foundation.NewKey[*anvilhttp.Server]("app.http")
	config := anvilhttp.DefaultServerConfig()
	config.Address = "127.0.0.1:8080"
	module := anvilhttp.Module("http", serverKey, config,
		func(resolver foundation.Resolver) (stdhttp.Handler, error) {
			return handler, nil
		},
	)
	app, err := anvil.New().Register(module).Build(ctx)
	if err != nil {
		return err
	}
	return app.Run(ctx, foundation.HTTP)
	// doc-example:end http-kernel-1
}
