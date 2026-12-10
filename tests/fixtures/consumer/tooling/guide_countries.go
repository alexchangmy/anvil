package tooling

import (
	"context"

	"github.com/alexchangmy/anvil/countries"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/seed"
	"github.com/alexchangmy/anvil/extensions"
)

func seedCountries(ctx context.Context, store *extensions.Store, database *database.DB) error {
	// doc-example:begin countries-1
	// Register countries.Migrations() in the ordinary migration registry first.
	seeders, err := seed.New(countries.Seeder(store))
	if err != nil {
		return err
	}
	result, err := seeders.Run(ctx, database, countries.SeederID)
	if err != nil {
		return err
	}

	code, err := countries.ParseCode("my")
	if err != nil {
		return err
	}
	malaysia, err := countries.Find(ctx, store, code)
	if err != nil {
		return err
	}
	// doc-example:end countries-1
	_ = result
	_ = malaysia
	return err
}
