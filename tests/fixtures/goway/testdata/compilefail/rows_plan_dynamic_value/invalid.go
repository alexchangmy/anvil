package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

type row struct {
	Age   int
	Email string
}

func bind(b rows.AnvilPlanBuilder[models.User, row], r *row, slot rows.AnvilDynamicSlot[models.User, string]) {
	rows.AnvilBindPlanDynamic(b, &r.Age, slot)
}
