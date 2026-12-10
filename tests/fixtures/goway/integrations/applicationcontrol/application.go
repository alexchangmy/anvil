// Package applicationcontrol measures application construction without table registration.
package applicationcontrol

import "github.com/alexchangmy/anvil/application"

func Application(settings application.Settings) *application.Builder {
	return application.New(settings)
}
