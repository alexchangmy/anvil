package invalid

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

func widen(slot rows.AnvilDynamicSlot[models.User, string]) rows.AnvilDynamicSlot[models.User, int] {
	return rows.AnvilDynamicSlot[models.User, int](slot)
}
