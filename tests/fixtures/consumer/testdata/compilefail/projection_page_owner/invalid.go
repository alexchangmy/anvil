package invalid

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/reports"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

func wrong(q rows.Query[models.User, reports.UserSummary]) {
	p, _ := rows.Read(q).Paginate(nil, nil, orm.PageRequest{})
	var _ orm.PageResult[models.User] = p
}
