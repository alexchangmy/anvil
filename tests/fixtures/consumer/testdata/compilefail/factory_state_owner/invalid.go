package compilefail

import (
	"anvil.test/consumer/models"
	"anvil.test/consumer/tooling"
	"context"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/testkit/factory"
)

func invalid() {
	records, _ := tooling.Records()
	var state factory.State[[]orm.Assignment[models.User]] = func(context.Context, []orm.Assignment[models.User]) ([]orm.Assignment[models.User], error) {
		return []orm.Assignment[models.User]{}, nil
	}
	_, _ = records.WithStates(state)
}
