package consumer_test

import (
	"context"
	"testing"

	"anvil.test/consumer/models"
	anvil "github.com/alexchangmy/anvil"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/postgres"
	"github.com/alexchangmy/anvil/foundation"
	"github.com/alexchangmy/anvil/testkit"
	pgtest "github.com/alexchangmy/anvil/testkit/postgres"
)

func TestPostgresConsumerAssemblyQueryAndTransaction(t *testing.T) {
	config := pgtest.Config(t)
	key := foundation.NewKey[*database.DB]("consumer.database")
	app := testkit.Start(t, anvil.New().Register(postgres.Module("database", key, config)))
	db, err := foundation.Resolve(app.Services(), key)
	if err != nil {
		t.Fatal(err)
	}
	var expected int64 = 42
	var actual int64
	if err := database.ScanOne(t.Context(), db, "SELECT $1::bigint", []any{expected}, &actual); err != nil || actual != expected {
		t.Fatalf("consumer parameterized query: %v", err)
	}
	boundStatus, err := models.StatusCodec().Bind(models.StatusActive)
	if err != nil {
		t.Fatal(err)
	}
	var status models.Status
	if err := database.ScanOne(t.Context(), db, "SELECT $1::text", []any{boundStatus}, models.StatusCodec().Scan(&status)); err != nil || status != models.StatusActive {
		t.Fatal("generated enum codec failed against PostgreSQL")
	}
	if err := database.ScanOne(t.Context(), db, "SELECT 'unknown'::text", nil, models.StatusCodec().Scan(&status)); err == nil || status != models.StatusActive {
		t.Fatal("invalid stored enum accepted or changed typed destination")
	}
	committed := false
	err = db.Transaction(t.Context(), func(tx *database.Tx) error {
		var value int64
		if err := database.ScanOne(t.Context(), tx, "SELECT $1::bigint", []any{expected}, &value); err != nil {
			return err
		}
		if value != expected {
			t.Error("transaction parameter changed")
		}
		return tx.AfterCommit(func(context.Context) error { committed = true; return nil })
	})
	if err != nil || !committed {
		t.Fatalf("consumer transaction: %v", err)
	}
}
