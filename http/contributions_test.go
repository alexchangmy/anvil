package http_test

import (
	"context"
	"errors"
	stdhttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/alexchangmy/anvil/fault"
	"github.com/alexchangmy/anvil/foundation"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/plugin"
)

func TestPluginRoutesAndMiddlewareUseNativeRouter(t *testing.T) {
	key := foundation.NewKey[*anvilhttp.Router]("reports.router")
	route := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "reports.index", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/reports"))
	register := func(message string) func(*foundation.Registrar) error {
		return func(r *foundation.Registrar) error {
			return anvilhttp.RegisterRoute(r, key, route, func(foundation.Resolver) (anvilhttp.RouteRegistration, error) {
				return anvilhttp.HandleRaw(route, func(w stdhttp.ResponseWriter, _ *stdhttp.Request, _ anvilhttp.NoPath) {
					_, _ = w.Write([]byte(message))
				}), nil
			})
		}
	}
	extension := plugin.Module{Declaration: plugin.Manifest{ID: "reports", Version: "1.0.0", Framework: "^0.1.0"}, OnRegister: func(r *plugin.Registrar) error {
		if err := register("default")(r); err != nil {
			return err
		}
		return anvilhttp.RegisterMiddleware(r, key, anvilhttp.DefineMiddleware("reports.header", func(next stdhttp.Handler) (stdhttp.Handler, error) {
			return stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, request *stdhttp.Request) {
				w.Header().Set("X-Plugin", "reports")
				next.ServeHTTP(w, request)
			}), nil
		}))
	}}
	routerModule := foundation.Module{Name: "http", OnRegister: func(r *foundation.Registrar) error { return anvilhttp.RegisterRouter(r, key) }}
	app, err := foundation.NewBuilder().Register(routerModule).RegisterPlugin(extension).OverrideContributions("application", register("custom")).Build(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	router, err := foundation.Resolve(app.Services(), key)
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest("GET", "/reports", nil))
	if response.Code != 200 || response.Body.String() != "custom" || response.Header().Get("X-Plugin") != "reports" {
		t.Fatalf("contributed route response: %v", response.Result())
	}
	if routes := router.Routes(); len(routes) != 1 || len(routes[0].Middlewares) != 1 || routes[0].Middlewares[0] != "reports.header" {
		t.Fatalf("middleware metadata: %+v", routes)
	}
	duplicate := plugin.Module{Declaration: plugin.Manifest{ID: "duplicate", Version: "1.0.0", Framework: "*"}, OnRegister: register("duplicate")}
	_, err = foundation.NewBuilder().Register(routerModule).RegisterPlugin(extension, duplicate).Build(t.Context())
	var duplicateFault *fault.Error
	if !errors.Is(err, fault.Duplicate) || !errors.As(err, &duplicateFault) || !strings.Contains(duplicateFault.Message(), "plugin:reports") || !strings.Contains(duplicateFault.Message(), "plugin:duplicate") {
		t.Fatalf("duplicate route owners: %v", err)
	}
	_, err = foundation.NewBuilder().RegisterPlugin(extension).Build(t.Context())
	if !errors.Is(err, fault.Missing) {
		t.Fatalf("orphan route contributions accepted: %v", err)
	}
}

// RegisterSPA composes a SPA with a router assembled from contributions; its
// declaration is checked when registered and its assets when the router is
// built, both during Build.
func TestRegisterSPAComposesWithContributedRouter(t *testing.T) {
	key := foundation.NewKey[*anvilhttp.Router]("portal.router")
	assets := foundation.NewKey[*anvilhttp.Assets]("portal.assets")
	source := anvilhttp.FilesystemAssets(fstest.MapFS{"index.html": {Data: []byte("portal shell")}})
	build := func(id anvilhttp.RouteID, assetsKey foundation.Key[*anvilhttp.Assets], prefix string) (*foundation.App, error) {
		config := anvilhttp.DefaultSPAConfig()
		config.Prefix = prefix
		return foundation.NewBuilder().Register(anvilhttp.AssetsModule("assets", assets, anvilhttp.DefaultAssetsConfig(source)), foundation.Module{Name: "http", OnRegister: func(r *foundation.Registrar) error {
			if err := anvilhttp.RegisterRouter(r, key); err != nil {
				return err
			}
			return anvilhttp.RegisterSPA(r, key, id, assetsKey, config)
		}}).Build(t.Context())
	}
	app, err := build("portal", assets, "/portal")
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.Shutdown(context.Background()) })
	router, err := foundation.Resolve(app.Services(), key)
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	request := httptest.NewRequest("GET", "/portal/settings", nil)
	request.Header.Set("Accept", "text/html")
	router.ServeHTTP(response, request)
	if response.Code != 200 || response.Body.String() != "portal shell" {
		t.Fatal("contributed SPA did not serve its entry", response.Code, response.Body.String())
	}
	for name, test := range map[string]struct {
		id     anvilhttp.RouteID
		assets foundation.Key[*anvilhttp.Assets]
		prefix string
		kind   error
	}{
		"unknown assets": {"portal", foundation.NewKey[*anvilhttp.Assets]("portal.none"), "/portal", fault.Missing},
		"no assets key":  {"portal", foundation.Key[*anvilhttp.Assets]{}, "/portal", fault.Invalid},
		"route ID":       {"Portal Route", assets, "/portal", fault.Invalid},
		"prefix":         {"portal", assets, "portal", fault.Invalid},
	} {
		if _, err := build(test.id, test.assets, test.prefix); !errors.Is(err, test.kind) {
			t.Fatalf("%s: expected %v, got %v", name, test.kind, err)
		}
	}
}
