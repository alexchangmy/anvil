package nullable_json_like

import (
	c "anvil.test/goway/coremodels"
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.Like(c.Records.MaybeSettings, "%x%")
