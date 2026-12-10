package invalid

import (
	"anvil.test/consumer/bootstrap"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/http"
)

func invalid(group http.GuardBinding[bootstrap.Member], operator auth.Guard[bootstrap.Operator]) {
	_, _ = group.Select(operator)
}
