package invalid

import (
	a "anvil.test/goway/models/extensions"
	"context"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/testkit/factory"
)

func invalid() {
	f, _ := factory.Define(a.Articles.Table, func(context.Context, factory.Sequence) ([]orm.Assignment[a.Article], error) { return nil, nil })
	var state factory.State[[]orm.Assignment[a.Author]]
	_, _ = f.WithStates(state)
}
