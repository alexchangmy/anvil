package inspection_test

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	anvil "github.com/alexchangmy/anvil"
	"github.com/alexchangmy/anvil/cli"
	"github.com/alexchangmy/anvil/config"
	"github.com/alexchangmy/anvil/contract"
	"github.com/alexchangmy/anvil/contract/manifest"
	"github.com/alexchangmy/anvil/foundation"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/inspection"
	"github.com/alexchangmy/anvil/jobs"
	"github.com/alexchangmy/anvil/schedule"
	"github.com/alexchangmy/anvil/secret"
)

type Work struct {
	Number int `json:"number"`
}
type settings struct {
	Password secret.String
	Name     string
}

func TestInspectionReusesDeclarationsWithoutConstructingOrExecuting(t *testing.T) {
	provider := foundation.Module{Name: "pure", OnRegister: func(r *foundation.Registrar) error {
		return foundation.Factory(r, foundation.NewKey[string]("unused.service"), func(foundation.Resolver) (string, error) { t.Error("inspection constructed a service"); return "", nil })
	}, OnBoot: func(context.Context, *foundation.Runtime) error { t.Error("inspection booted services"); return nil }}
	builder := anvil.New().Register(provider)
	endpoint := anvilhttp.DefineEndpoint(anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "status", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/status")), anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.JSONResponse(200, contract.StringJSON[string]()))
	router, err := anvilhttp.NewRouter(endpoint.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (string, error) {
		t.Error("inspection executed an endpoint")
		return "", nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	job := jobs.Define[Work]("work", 1, jobs.DefaultPolicy("default"))
	declaration, err := job.Declare(func(context.Context, Work) error { t.Error("inspection executed a job"); return nil })
	if err != nil {
		t.Fatal(err)
	}
	jobRegistry, err := jobs.NewRegistry(declaration)
	if err != nil {
		t.Fatal(err)
	}
	scheduled, err := schedule.Every("hourly", time.Hour, func(context.Context, schedule.Invocation) error {
		t.Error("inspection executed a schedule")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	options := scheduled.Options()
	options.Environments = []string{"testing"}
	scheduled, err = scheduled.With(options)
	if err != nil {
		t.Fatal(err)
	}
	schedules, err := schedule.NewRegistry(scheduled)
	if err != nil {
		t.Fatal(err)
	}
	contracts, err := manifest.Build(t.Context(), manifest.Sources{HTTP: router})
	if err != nil {
		t.Fatal(err)
	}
	password := config.Secret("db.password", func(s *settings) *secret.String { return &s.Password })
	name := config.String("app.name", func(s *settings) *string { return &s.Name })
	schema, err := config.New(password, name)
	if err != nil {
		t.Fatal(err)
	}
	_, provenance, err := schema.Load(settings{Password: secret.New("private-password"), Name: "private-name"}, config.Inputs[settings]{})
	if err != nil {
		t.Fatal(err)
	}
	sources := inspection.Sources{Builder: builder, HTTP: router, Jobs: jobRegistry, Schedules: schedules, Contracts: contracts, Configuration: []config.Report{provenance}}
	report, err := inspection.Collect(t.Context(), sources)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Routes) != 1 || len(report.Jobs) != 1 || len(report.Schedules) != 1 || len(report.Assembly.Providers) != 1 || len(report.Contracts.HTTP) != 1 || len(report.Configuration) != 2 {
		t.Fatal("inspection omitted declarations")
	}
	report.Jobs[0].Policy.Backoff[0] = 0
	report.Schedules[0].Environments[0] = "changed"
	report.Routes[0].ID = "changed"
	again, err := inspection.Collect(t.Context(), sources)
	if err != nil || again.Jobs[0].Policy.Backoff[0] == 0 || again.Schedules[0].Environments[0] != "testing" || again.Routes[0].ID != "status" {
		t.Fatal("inspection exposed registry-owned state", err)
	}
	var output strings.Builder
	if err := inspection.Write(t.Context(), &output, again, inspection.Arguments{Section: inspection.All, Format: inspection.JSON}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(output.String(), "private-password") || strings.Contains(output.String(), "private-name") || !strings.Contains(output.String(), "db.password") {
		t.Fatal("configuration provenance disclosed setting values or omitted names")
	}
	var commands *cli.Registry
	inspect, err := inspection.Command("inspect", func(ctx context.Context) (inspection.Report, error) {
		sources.Commands = commands
		return inspection.Collect(ctx, sources)
	})
	if err != nil {
		t.Fatal(err)
	}
	commands, err = cli.New(inspect)
	if err != nil {
		t.Fatal(err)
	}
	invocation, err := commands.Parse([]string{"inspect", "--section", "commands", "--format", "json"}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	output.Reset()
	if err := invocation.Run(t.Context(), nil, cli.Streams{In: strings.NewReader(""), Out: &output, Err: io.Discard}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), `"name":"inspect"`) {
		t.Fatal("inspection duplicated or lost its final command registry")
	}
}
