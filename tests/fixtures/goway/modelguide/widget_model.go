package modelguide

import (
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/model"
)

//anvil:model table=widgets key=ID var=Widgets
type Widget struct {
	ID model.ID[Widget]
}

func WidgetTables() []orm.CheckedTable { return []orm.CheckedTable{Widgets} }
