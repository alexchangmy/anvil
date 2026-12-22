package bootstrap

import (
	"github.com/alexchangmy/anvil/application"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/foundation"
)

// doc-example:begin application-service
// Directory reads members through the application's default database.
type Directory struct {
	database *database.DB
}

// DirectoryKey identifies the one Directory of an application.
var DirectoryKey = foundation.NewKey[*Directory]("members.directory")

func registerDirectory(builder *application.Builder) {
	builder.Register(application.Service(DirectoryKey, func(services application.Services) (*Directory, error) {
		db, err := services.Database()
		if err != nil {
			return nil, err
		}
		return &Directory{database: db}, nil
	}))
}

// doc-example:end application-service
