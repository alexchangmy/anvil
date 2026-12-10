package observer_counts

import "github.com/alexchangmy/anvil/database/lifecycle"

type model struct{}

func Inspect(set lifecycle.Observers) lifecycle.RegistrationCounts {
	return lifecycle.CountObservers[model](set)
}
