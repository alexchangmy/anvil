package invalid

import (
	"anvil.test/consumer/limiting"
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/model"
	"net/http"
)

func wrong(l limiting.MemberLimiter) {
	_ = limiting.MemberMiddleware(l, func(*http.Request) (model.ID[models.User], error) { return model.ID[models.User]{}, nil })
}
