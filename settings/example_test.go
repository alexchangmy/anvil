package settings_test

import (
	"context"
	"log"

	"github.com/alexchangmy/anvil/contract"
	"github.com/alexchangmy/anvil/settings"
)

// ExampleDefine declares a setting once, then writes and reads it. Register
// siteName.Registration() in application.FeatureDeclarations.Settings.
func ExampleDefine() {
	ctx := context.Background()
	siteName := settings.Define("site.name", 1, contract.StringJSON[string](),
		settings.Presentation{Label: "Site name", Public: true})

	var manager *settings.Manager // obtained from application.Services.Settings
	if err := siteName.Set(ctx, manager, "Shop"); err != nil {
		log.Fatal(err)
	}
	name, err := siteName.GetOr(ctx, manager, "Untitled")
	if err != nil {
		log.Fatal(err)
	}
	log.Print(name)
}
