package invalid

import (
	"anvil.test/goway/models"
	auditrecord "github.com/alexchangmy/anvil/audit/record"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/model"
)

func f(h auditrecord.Model[models.User, model.ID[models.User]]) {
	_, _ = orm.AuditReadNullable(h, models.Users.Email)
}
