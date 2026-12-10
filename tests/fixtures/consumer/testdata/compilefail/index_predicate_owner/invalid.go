package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.OnConflict(orm.ConflictKey(models.Users.Email)).TargetWhere(orm.Eq(models.WriteRecords.Name, "schema"))
