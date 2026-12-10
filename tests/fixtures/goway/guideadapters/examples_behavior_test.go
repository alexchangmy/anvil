package guideadapters_test

import "time"

import (
	"testing"

	"anvil.test/goway/guideadapters"
	"anvil.test/goway/models"
	ext "anvil.test/goway/models/extensions"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/model"
)

func TestGuideDeclarations(t *testing.T) {
	if err := orm.Check(append(Tables(), Accounts, models.Users)...); err != nil {
		t.Fatal(err)
	}
	if err := ext.ArticleDeclaration().Validate(); err != nil {
		t.Fatal(err)
	}
	id, err := model.NewIDAt[models.User](time.Now())
	if err != nil {
		t.Fatal(err)
	}
	restored, err := restoreUser(models.User{ID: id})
	if err != nil || restored.Key() != id {
		t.Fatal("identity example did not preserve the key", err)
	}
	if _, err := guideadapters.WithOrigin(t.Context(), Account{ID: 7, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if err := accountProvider(nil).Validate(); err != nil {
		t.Fatal(err)
	}
	factory, err := usersFactory()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := factory.Draft(t.Context()); err != nil {
		t.Fatal(err)
	}
}
