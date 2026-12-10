package invalid

import (
	"anvil.test/consumer/httppagination"
	"github.com/alexchangmy/anvil/database/orm"
)

func wrong(page httppagination.CursorListResult) {
	position, _ := page.Next().Get()
	var _ orm.Cursor[httppagination.MemberResponse] = position
}
