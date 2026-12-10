package model_id_owner_conversion

import (
	m "anvil.test/goway/models"
	model "github.com/alexchangmy/anvil/model"
)

var _ = model.ID[m.User](model.ID[m.Order]{})
