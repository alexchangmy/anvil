package invalid

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/recursivequeries"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

type parentAlias struct{}

func invalid(self rows.RecursiveSelf[recursivequeries.Node]) {
	parent := rows.AsRecord[parentAlias](self, "parent")
	_ = expr.Eq(expr.At(rows.Scope(parent), recursivequeries.Nodes.Code), models.User{}.ID)
}
