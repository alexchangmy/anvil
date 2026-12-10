package invalid

import (
	"anvil.test/goway/integrations"
	"github.com/alexchangmy/anvil/database/orm"
)

func wrong(page integrations.CursorResult) {
	position, _ := page.Next().Get()
	var _ orm.Cursor[integrations.Response] = position
}
