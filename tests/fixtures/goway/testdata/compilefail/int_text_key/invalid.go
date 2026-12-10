package int_text_key

import (
	"anvil.test/goway/models"
	"github.com/alexchangmy/anvil/database/orm"
)

func F() { orm.TextKey(models.WriteRecords.Key()) }
