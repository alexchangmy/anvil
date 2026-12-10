package probe

import (
	"context"

	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/model"
)

func Write(ctx context.Context, db *database.DB, id model.ID[models.User]) error {
	q := models.Users.Query().Where(orm.Eq(models.Users.Email, "Ada"))
	_, err := orm.Update(ctx, db, q, models.Users.Key(), id, orm.Set(models.Users.Email, "Grace"))
	if err != nil {
		return err
	}
	_, err = orm.Delete(ctx, db, q, models.Users.Key(), id)
	return err
}
