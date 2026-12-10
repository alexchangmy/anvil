package model_owner

import (
	m "anvil.test/goway/models"
	model "github.com/alexchangmy/anvil/model"
)

func takes(model.ID[m.User]) {}
func F()                     { takes(model.ID[m.Order]{}) }
