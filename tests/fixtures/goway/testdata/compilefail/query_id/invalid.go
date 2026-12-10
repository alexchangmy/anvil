package query_id

import orm "github.com/alexchangmy/anvil/database/orm"

import (
	m "anvil.test/goway/models"
	model "github.com/alexchangmy/anvil/model"
)

var _, _ = orm.Require(nil, nil, m.Users.Query().Where(orm.Eq(m.Users.ID, model.ID[m.Order]{})))
