package articles

import (
	"context"

	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/seed"
	"github.com/alexchangmy/anvil/model"
)

// doc-example:begin seed-reference-data
func AuthorSeeder(id model.ID[Author], name string) seed.Definition {
	return seed.Definition{ID: "articles.author", Run: func(ctx context.Context, tx *database.Tx) error {
		_, err := orm.Upsert(ctx, tx, Authors.Query(),
			orm.OnConflict(orm.ConflictKey(Authors.Key())).DoNothing(),
			orm.Set(Authors.Key(), id), orm.Set(Authors.Name, name))
		return err
	}}
}

func SeedAuthors(ctx context.Context, db *database.DB, id model.ID[Author], name string) (seed.Result, error) {
	registry, err := seed.New(AuthorSeeder(id, name))
	if err != nil {
		return seed.Result{}, err
	}
	return registry.Run(ctx, db, "articles.author")
}

// doc-example:end seed-reference-data
