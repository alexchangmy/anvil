package tooling

import (
	"testing"

	"github.com/alexchangmy/anvil/application"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/telemetry"
	telemetrytest "github.com/alexchangmy/anvil/testkit/telemetry"
)

func assertBrowserIssue(t *testing.T, app *application.App) {
	// doc-example:begin persisted-telemetry-3
	engine, err := app.Resources().Telemetry()
	if err != nil {
		t.Fatal(err)
	}
	// Exercise browser admission and wait for any asynchronous error reporters.
	telemetrytest.Flush(t, engine)
	issues, err := engine.Reader().Issues(t.Context(), telemetry.IssueQuery{
		Source: telemetry.SourceBrowser,
		Page:   orm.Page(1, 10),
	})
	if err != nil {
		t.Fatal(err)
	}
	if issues.Total != 1 {
		t.Fatalf("browser issues = %d, want 1", issues.Total)
	}
	// doc-example:end persisted-telemetry-3
}
