package invalid

import (
	"anvil.test/consumer/bootstrap"
	"github.com/alexchangmy/anvil/application"
	"github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
)

func invalid(guard application.BrowserGuard[bootstrap.Member, model.ID[bootstrap.Member]]) {
	var operator http.GuardBinding[bootstrap.Operator] = guard.Binding
	_ = operator
}
