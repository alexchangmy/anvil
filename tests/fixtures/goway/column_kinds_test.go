package goway_test

import (
	"anvil.test/goway/coremodels"
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	ormrows "github.com/alexchangmy/anvil/database/orm/rows"
	"testing"
)

func TestCoreDeclarations(t *testing.T) {
	if err := orm.Check(coremodels.Records, coremodels.Durations); err != nil {
		t.Fatal(err)
	}
	_ = coremodels.Records.Query().OrderBy(orm.Asc(coremodels.Records.Settings), orm.Desc(coremodels.Records.Settings), orm.Asc(coremodels.Records.MaybeSettings), orm.Desc(coremodels.Records.MaybeSettings))
	_ = ormrows.SelectValue(coremodels.Records.Query(), coremodels.Records.Settings)
	_ = ormrows.SelectValue(coremodels.Records.Query(), coremodels.Records.MaybeSettings)
	_ = ormrows.SelectValue(coremodels.Records.Query(), coremodels.Records.Period)
	_ = ormrows.SelectValue(coremodels.Records.Query(), coremodels.Records.MaybePeriod)
	_ = orm.Lock(models.Users.Query().Where(orm.Eq(models.Users.ID, models.User{}.ID)))
}
