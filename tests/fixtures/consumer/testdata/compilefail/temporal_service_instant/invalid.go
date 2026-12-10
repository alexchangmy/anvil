package invalid

import "github.com/alexchangmy/anvil/temporal"

func invalid(dates temporal.Service, date temporal.Date) { _, _ = dates.Format(date) }
