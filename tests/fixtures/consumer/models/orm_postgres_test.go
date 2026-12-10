package models_test

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	"github.com/alexchangmy/anvil/tests/oracle"

	"testing"

	"anvil.test/consumer/internal/queryfixture"
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database"
)

func TestPostgresSharedDeclarationRelationParity(t *testing.T) {
	queryfixture.RunStable(t, func(tx *database.Tx, _ []models.User) error {
		got, err := orm.All(t.Context(), tx, models.Users.Query().With(models.UserLinks.Introducer, models.UserLinks.Referrals, models.UserLinks.Orders, models.UserValues.OrderCount, models.UserValues.OrderTotal, models.UserValues.OrderAverage, models.UserValues.OrderMinimum, models.UserValues.OrderMaximum).OrderBy(orm.Asc(models.Users.Email)))
		if err != nil {
			return err
		}

		if !oracleEqual(t, "consumer/models/postgres/hydration", oracle.ModelSnapshot(got)) {
			t.Fatal("shared declarations changed relation slots or aggregate values")
		}
		return nil
	})
}
