package invalid

import (
	"context"

	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/datatable"
)

var slot = datatable.NewDynamicSlot[models.User, int]()

var _ = datatable.BindDynamic(slot, func(context.Context, struct{}) expr.Selected[models.User, string] {
	return expr.AsSelected(expr.Row(expr.Value(models.Users.Email)))
})
