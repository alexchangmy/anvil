package invalid

import (
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

var other = rows.ConflictRowsOf(models.WriteRecords.Query())
var _ = rows.ConflictWhereRows(orm.OnConflict(orm.ConflictKey(models.Users.Email)).DoUpdate(orm.ConflictIncoming(models.Users.Age)), expr.Eq(expr.At(other.Proposed(), models.WriteRecords.Enabled), true))
