package auditqueries

import (
	"errors"

	"github.com/alexchangmy/anvil/audit"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/foundation"
)

var Pool = foundation.NewKey[*database.DB]("consumer.audit.database")
var History = foundation.NewKey[*audit.Recorder]("consumer.audit.recorder")
var ErrRejected = errors.New("account rejected after audit recording")
