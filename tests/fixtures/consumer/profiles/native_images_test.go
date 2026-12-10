//go:build cgo && (darwin || linux || freebsd || windows)

package profiles_test

import (
	"context"
	"os"
	"testing"

	"anvil.test/consumer/profiles"
	"github.com/alexchangmy/anvil/application"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/imaging"
	"github.com/alexchangmy/anvil/validation"
	imagingvalidation "github.com/alexchangmy/anvil/validation/imaging"
)

func TestConfiguredNativeImageService(t *testing.T) {
	app, err := application.New(profiles.NativeImageSettings()).Build(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := app.Shutdown(context.Background()); err != nil {
			t.Error(err)
		}
	})
	if err := app.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	services := app.Resources()
	engine, err := services.Image()
	if err != nil {
		t.Fatal(err)
	}
	if engine.Capabilities().Backend != imaging.LibvipsBackend {
		if os.Getenv("ANVIL_TEST_VIPS_REQUIRED") == "1" {
			t.Fatal("required native backend unavailable", engine.NativeError())
		}
		t.Skip("libvips runtime unavailable")
	}
	rule := imagingvalidation.DimensionsWithEngine[anvilhttp.UploadedFile](engine, validation.DimensionConstraints{MaxWidth: 1024, MaxHeight: 1024})
	if err := validation.ValidateRule(rule); err != nil {
		t.Fatal(err)
	}
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40"><rect width="80" height="40" fill="#0080ff"/></svg>`)
	out, err := engine.ProcessBytes(t.Context(), svg, profiles.NativePortraitPlan())
	if err != nil || out.Info().Width != 64 || out.Info().Height != 64 || out.Info().Format != imaging.JPEG {
		t.Fatal("configured native portrait", err)
	}
	if err := app.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
	select {
	case <-engine.Done():
	default:
		t.Fatal("application did not close its native engine")
	}
}
