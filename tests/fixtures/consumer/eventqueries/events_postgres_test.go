package eventqueries_test

import orm "github.com/alexchangmy/anvil/database/orm"

import "github.com/alexchangmy/anvil"

import (
	"errors"
	"testing"

	"anvil.test/consumer/eventqueries"
	"anvil.test/consumer/observerqueries"

	"github.com/alexchangmy/anvil/attribution"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/postgres"
	"github.com/alexchangmy/anvil/events"
	"github.com/alexchangmy/anvil/foundation"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/testkit"
	pgtest "github.com/alexchangmy/anvil/testkit/postgres"
)

func TestModelObserverDispatchesTypedEventsOnlyAfterActualCommit(t *testing.T) {
	app := testkit.Start(t, anvil.New().Register(eventqueries.Domain(),
		events.Module("events", eventqueries.Bus, events.DefaultConfig()),
		postgres.Module("database", eventqueries.Pool, pgtest.Config(t))))
	db, err := foundation.Resolve(app.Services(), eventqueries.Pool)
	if err != nil {
		t.Fatal(err)
	}
	bus, err := foundation.Resolve(app.Services(), eventqueries.Bus)
	if err != nil {
		t.Fatal(err)
	}
	log, err := foundation.Resolve(app.Services(), eventqueries.Journal)
	if err != nil {
		t.Fatal(err)
	}
	namespace := pgtest.Namespace(t, db)
	path := `SET LOCAL search_path TO "` + namespace + `"`
	if err := db.Transaction(t.Context(), func(tx *database.Tx) error {
		if _, err := tx.Exec(t.Context(), path); err != nil {
			return err
		}
		_, err := tx.Exec(t.Context(), `CREATE TABLE observed_plain(id uuid PRIMARY KEY,name text NOT NULL)`)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	origin, err := (attribution.Origin{}).WithSystem("consumer.test")
	if err != nil {
		t.Fatal(err)
	}
	ctx, err := attribution.WithContext(t.Context(), origin)
	if err != nil {
		t.Fatal(err)
	}
	var saved observerqueries.Plain
	if err := db.Transaction(ctx, func(tx *database.Tx) error {
		if _, err := tx.Exec(ctx, path); err != nil {
			return err
		}
		var err error
		saved, err = orm.Insert(ctx, tx, observerqueries.Plains.Table, orm.Set(observerqueries.Plains.Name, "committed"))
		if err != nil {
			return err
		}
		if len(log.Entries()) != 0 {
			return errors.New("model event ran before outer commit")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	entries := log.Entries()
	if len(entries) != 1 || entries[0].Event.ID != saved.ID || entries[0].Origin != origin {
		t.Fatal("model event lost concrete key or origin")
	}
	rollback := errors.New("rollback model write")
	if err := db.Transaction(ctx, func(tx *database.Tx) error {
		if _, err := tx.Exec(ctx, path); err != nil {
			return err
		}
		if _, err := orm.Insert(ctx, tx, observerqueries.Plains.Table, orm.Set(observerqueries.Plains.Name, "rolled back")); err != nil {
			return err
		}
		return rollback
	}); !errors.Is(err, rollback) || len(log.Entries()) != 1 {
		t.Fatal("rolled back model dispatched an event", err)
	}
	rejected := errors.New("listener failed after commit")
	log.Reject(rejected)
	var retained model.ID[observerqueries.Plain]
	err = db.Transaction(ctx, func(tx *database.Tx) error {
		if _, err := tx.Exec(ctx, path); err != nil {
			return err
		}
		item, err := orm.Insert(ctx, tx, observerqueries.Plains.Table, orm.Set(observerqueries.Plains.Name, "retained"))
		retained = item.ID
		return err
	})
	var failure *database.Error
	if !errors.Is(err, database.AfterCommitFailed) || !errors.Is(err, rejected) || !errors.As(err, &failure) || failure.Outcome() != database.Committed {
		t.Fatal("listener failure hid committed state", err)
	}
	log.Reject(nil)
	if err := db.Transaction(ctx, func(tx *database.Tx) error {
		if _, err := tx.Exec(ctx, path); err != nil {
			return err
		}
		record, err := orm.RequireKey(ctx, tx, observerqueries.Plains.Table, retained)
		if err != nil {
			return err
		}
		if record.Name != "retained" {
			return errors.New("committed record missing")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	// Normal direct dispatch uses the same descriptor and concrete payload type.
	if err := eventqueries.Created.Dispatch(ctx, bus, eventqueries.RecordCreated{ID: saved.ID}); err != nil {
		t.Fatal(err)
	}
}
