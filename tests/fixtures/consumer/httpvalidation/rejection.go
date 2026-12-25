package httpvalidation

import (
	"context"
	"errors"
	"strconv"

	dto "anvil.test/consumer/httpdto"
	"anvil.test/consumer/httpendpoints"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/validation"
)

// ErrEmailTaken is the refusal of the domain service when another user has the address.
var ErrEmailTaken = errors.New("email address is taken")

// doc-example:begin reject-body-field
func handleUpdate(service httpendpoints.Service) func(context.Context, httpendpoints.UpdateRequest) (dto.UserResponse, error) {
	return func(ctx context.Context, input httpendpoints.UpdateRequest) (dto.UserResponse, error) {
		user, err := service.Update(ctx, input)
		if errors.Is(err, ErrEmailTaken) {
			return user, anvilhttp.RejectBody(ctx, dto.UpdateUserValidationFields().Email,
				validation.Spec{ID: "users.email_taken", Message: "This email address is already used."}, validation.Reject(""))
		}
		return user, err
	}
}

// doc-example:end reject-body-field

// Order is a request body with a list.
type Order struct {
	Lines []OrderLine `json:"lines"`
}

// OrderLine is one item of an Order.
type OrderLine struct {
	SKU string `json:"sku"`
}

// doc-example:begin reject-body-items
func RejectLines(ctx context.Context, order Order, taken []int) error {
	body := validation.DefineField("body", func(order Order) Order { return order })
	refused := validation.Hook(validation.Spec{ID: "orders.sku_taken", Message: "This item is already ordered."},
		func(_ context.Context, _ Order, report *validation.Report) error {
			for _, line := range taken {
				report.Add("lines", strconv.Itoa(line), "sku")
			}
			return nil
		})
	return validation.Check(validation.Rules(body, refused), ctx, order, validation.DefaultLimits())
}

// doc-example:end reject-body-items
