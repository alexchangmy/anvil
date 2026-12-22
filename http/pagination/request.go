package pagination

import (
	"context"

	"github.com/alexchangmy/anvil/database/orm"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/validation"
)

// Parameters retains generated domain filters and the actual ORM request.
type Parameters[F any] = parameters[F, orm.PageRequest]

type parameters[F, W any] struct {
	Filters F
	Page    W
}

// Request is the thin domain-handler input, with concrete path/filter types.
// Page is passed directly to orm.Paginate or orm.SimplePaginate, or to the
// Paginate or SimplePaginate method of a rows.Read result.
type Request[P, F any] = pageRequest[P, F, orm.PageRequest]

type pageRequest[P, F, W any] struct {
	Path    P
	Filters F
	Page    W
}

var validPageRequest = validation.Custom[orm.PageRequest](validation.Spec{
	ID: "pagination.page_request", Message: "The page request cannot be represented.",
}, func(_ context.Context, request orm.PageRequest) (bool, error) {
	return request.Validate() == nil, nil
})

func pageQuery[F any](filters anvilhttp.Query[F], config Config) anvilhttp.Query[Parameters[F]] {
	return anvilhttp.MergeQueries(
		anvilhttp.EmbedQuery(filters, func(input *Parameters[F]) *F { return &input.Filters }),
		anvilhttp.DefineQuery(
			anvilhttp.DefaultQueryParam(config.NumberParam, anvilhttp.IntegerQuery[int](), 1, func(input *Parameters[F]) *int { return &input.Page.Number }).WithPresentation(labelPresentation(NumberLabelKey)),
			anvilhttp.DefaultQueryParam(config.SizeParam, anvilhttp.IntegerQuery[int](), config.DefaultSize, func(input *Parameters[F]) *int { return &input.Page.Size }).WithPresentation(labelPresentation(SizeLabelKey)),
		),
	)
}
func pageRules[F any](config Config) validation.Rule[Parameters[F]] {
	number := validation.WithLabelKey(validation.WithLabel(validation.DefineField(config.NumberParam, func(request orm.PageRequest) int { return request.Number }), numberLabel), NumberLabelKey)
	size := validation.WithLabelKey(validation.WithLabel(validation.DefineField(config.SizeParam, func(request orm.PageRequest) int { return request.Size }), sizeLabel), SizeLabelKey)
	rule := validation.Bail(
		validation.Rules(number, validation.Min(1), validation.Max(config.maximumPage())),
		validation.Rules(size, validation.Min(1), validation.Max(config.MaximumSize)),
		validPageRequest,
	)
	return validation.Embed(rule, func(input Parameters[F]) orm.PageRequest { return input.Page })
}
func request[P, F, W any](input anvilhttp.Input[P, parameters[F, W], anvilhttp.NoBody]) pageRequest[P, F, W] {
	return pageRequest[P, F, W]{Path: input.Path, Filters: input.Query.Filters, Page: input.Query.Page}
}
