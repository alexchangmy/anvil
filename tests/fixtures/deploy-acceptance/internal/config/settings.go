package config

import (
	"fmt"
	"os"
	"time"

	"github.com/alexchangmy/anvil/application"
	anvilconfig "github.com/alexchangmy/anvil/config"
	"github.com/alexchangmy/anvil/config/toml"
)

// BuildRelease is set by the normal deployment builder.
var BuildRelease = "development"

//anvil:config
type Settings struct {
	App       application.Settings
	Project   ProjectSettings
	Fixture   FixtureSettings
	Transport TransportSettings
	Web       WebSettings
	Developer DeveloperSettings
}

type ProjectSettings struct{ Name, Env string }
type FixtureSettings struct{ Readiness string }
type TransportSettings struct{ UploadDirectory string }
type WebSettings struct{ PublicDir string }
type DeveloperSettings struct{ LogDirectory, SourceMapDirectory, Release string }

func Defaults() Settings {
	app := application.DefaultSettings()
	app.ShutdownTimeout = 35 * time.Second
	app.HTTP.Server.ShutdownTimeout = 20 * time.Second
	app.HTTP.Probes.Readiness = true
	app.Features.Health.Enabled = true
	app.Worker.Config.DrainTimeout = 20 * time.Second
	return Settings{App: app, Project: ProjectSettings{Name: "deployacceptance", Env: "testing"},
		Fixture: FixtureSettings{Readiness: "healthy"}, Developer: DeveloperSettings{Release: BuildRelease}}
}

func Load(path, envFile string) (Settings, anvilconfig.Report, error) {
	schema, err := SettingsConfigSchema()
	if err != nil {
		return Settings{}, anvilconfig.Report{}, err
	}
	inputs := anvilconfig.Inputs[Settings]{Environment: os.LookupEnv, EnvFile: anvilconfig.EnvFile{Path: envFile}}
	var settings Settings
	var report anvilconfig.Report
	if path == "" {
		settings, report, err = schema.Load(Defaults(), inputs)
	} else {
		settings, report, err = toml.LoadFile(path, schema, Defaults(), inputs, toml.Options{})
	}
	if err != nil {
		return Settings{}, anvilconfig.Report{}, err
	}
	switch settings.Fixture.Readiness {
	case "healthy", "fail", "hold", "refuse":
	default:
		return Settings{}, anvilconfig.Report{}, fmt.Errorf("fixture readiness must be healthy, fail, hold or refuse")
	}
	settings.Developer.Release = BuildRelease
	return settings, report, nil
}
