package seeding

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"context"

	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/seed"
)

// RecordSeeder retains the caller's transaction and normal ORM write pipeline.
func RecordSeeder(name string) seed.Definition {
	return seed.Definition{ID: "fixture.records", Run: func(ctx context.Context, tx *database.Tx) error {
		_, err := orm.Insert(ctx, tx, models.WriteRecords.Table, orm.Set(models.WriteRecords.Name, name))
		return err
	}}
}
