package invalid

import (
	"anvil.test/consumer/httppagination"
	"anvil.test/consumer/models"
	"anvil.test/consumer/mutatorqueries"
	"context"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/http/pagination"
)

func wrong() {
	_, _ = pagination.MapCursorPage[mutatorqueries.Member, httppagination.MemberResponse](context.Background(), orm.CursorPage[models.User]{}, httppagination.PresentMember)
}
