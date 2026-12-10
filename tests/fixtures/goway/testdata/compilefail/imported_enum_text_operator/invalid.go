package imported_enum_text_operator

import (
	c "anvil.test/goway/coremodels"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.Like(c.Records.Status, "active%")
