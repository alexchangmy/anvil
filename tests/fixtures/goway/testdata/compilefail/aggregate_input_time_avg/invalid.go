package aggregate_input_time_avg

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"time"
)

type input struct{ Text string }

var _ = expr.Avg(orm.InputTime[models.User, input, time.Time]{})
