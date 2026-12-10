package invalid

import (
	a "anvil.test/goway/models/extensions"
	"context"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/testkit/factory"
)

var _, _ = factory.Define(a.Articles.Table, func(context.Context, factory.Sequence) ([]orm.Assignment[a.Author], error) { return nil, nil })
