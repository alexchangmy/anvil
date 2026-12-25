package guessednames

import (
	"context"
	"testing"
	"time"

	"anvil.test/consumer/background"
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/auth/token"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/jobs"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/testkit"
	"github.com/alexchangmy/anvil/testkit/dbassert"
	httptest "github.com/alexchangmy/anvil/testkit/http"
	jobstest "github.com/alexchangmy/anvil/testkit/jobs"
)

type actor struct {
	tokens *token.Tokens[models.User, model.ID[models.User]]
	proof  auth.Proof[models.User, model.ID[models.User]]
	user   models.User
}

// fakes only compiles the calls; testkit's own tests and the tooling fixture run them.
func fakes(t *testing.T, client *httptest.Client, ada actor, connection *jobs.Connection, db database.Executor, clock *testkit.Clock) {
	tokens, proof, user := ada.tokens, ada.proof, ada.user
	// doc-example:begin guessed-fakes
	// actingAs, testkit.ActingAs; ActingAsSession for a session guard
	client = httptest.ActingAsToken(t, client, tokens, proof, token.IssueOptions[models.User]{Name: "test"})
	// Queue::fake, assertPushed, testkit.FakeQueue: without a worker the job stays queued
	jobstest.AssertPushed(t, connection.Dispatcher(), background.WelcomeJob, connection.DefaultQueue(), func(job background.Welcome) bool {
		return job.UserID == user.ID
	})
	// assertDatabaseHas
	dbassert.AssertExists(t, t.Context(), db, func(ctx context.Context, db database.Executor) (bool, error) {
		return orm.Exists(ctx, db, models.Users.Query().Where(orm.Eq(models.Users.Email, user.Email)))
	})
	// travel, travelTo: a testkit.Clock passed with application.WithClock
	clock.Advance(24 * time.Hour)
	// doc-example:end guessed-fakes
	_ = client
}

var _ = fakes
