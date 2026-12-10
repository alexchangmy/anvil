package invalid

import (
	"github.com/alexchangmy/anvil/database/orm"
)

var _ = orm.SimplePage[int]{}.Total
