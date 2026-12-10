package pagination

import (
	"context"
	"reflect"

	"github.com/alexchangmy/anvil/contract"
	"github.com/alexchangmy/anvil/database/orm"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/validation"
	"github.com/alexchangmy/anvil/value"
)

// CursorRequest retains the original model/projection owner in its ORM request.
// After and Before contain cursor positions, not credentials or authorization.
type CursorRequest[P, F, M any] = pageRequest[P, F, orm.CursorRequest[M]]

type cursorCodec[M any] struct{}

// Parse restores a model-owned cursor from its opaque token.
func (cursorCodec[M]) Parse(text string) (orm.Cursor[M], error) { return orm.ParseCursor[M](text) }

// Format validates the cursor and returns its opaque token.
func (cursorCodec[M]) Format(cursor orm.Cursor[M]) (string, error) {
	if err := cursor.Validate(); err != nil {
		return "", err
	}
	return cursor.Token(), nil
}

// CursorQuery supplies the same typed, bounded cursor codec to custom query
// declarations. Its scalar metadata preserves the original model/result owner.
// Successful parsing validates structure; query execution verifies scope.
func CursorQuery[M any]() anvilhttp.QueryCodec[orm.Cursor[M]] {
	// This published wire identity is independent of the shared Go implementation owner.
	id := contract.TypeID("github.com/alexchangmy/anvil/database/orm." + reflect.TypeFor[orm.Cursor[M]]().Name())
	return anvilhttp.DescribeURL[orm.Cursor[M]](cursorCodec[M]{}, contract.DefineScalar[orm.Cursor[M]](contract.Type{ID: id, Kind: contract.StringKind, NonEmpty: true}))
}

func cursorParameters[F, M any](filters anvilhttp.Query[F], config CursorConfig) anvilhttp.Query[parameters[F, orm.CursorRequest[M]]] {
	codec := CursorQuery[M]()
	return anvilhttp.MergeQueries(
		anvilhttp.EmbedQuery(filters, func(in *parameters[F, orm.CursorRequest[M]]) *F { return &in.Filters }),
		anvilhttp.DefineQuery(
			anvilhttp.OptionalQueryParam(config.AfterParam, codec, func(in *parameters[F, orm.CursorRequest[M]]) *value.Optional[orm.Cursor[M]] {
				return &in.Page.After
			}),
			anvilhttp.OptionalQueryParam(config.BeforeParam, codec, func(in *parameters[F, orm.CursorRequest[M]]) *value.Optional[orm.Cursor[M]] {
				return &in.Page.Before
			}),
			anvilhttp.DefaultQueryParam(config.SizeParam, anvilhttp.IntegerQuery[int](), config.DefaultSize, func(in *parameters[F, orm.CursorRequest[M]]) *int { return &in.Page.Size }).WithPresentation(labelPresentation(SizeLabelKey)),
		),
	)
}
func cursorRules[F, M any](config CursorConfig) validation.Rule[parameters[F, orm.CursorRequest[M]]] {
	size := validation.WithLabelKey(validation.WithLabel(validation.DefineField(config.SizeParam, func(in orm.CursorRequest[M]) int { return in.Size }), sizeLabel), SizeLabelKey)
	valid := validation.Custom[orm.CursorRequest[M]](validation.Spec{ID: "pagination.cursor_request", Message: "Supply at most one valid cursor direction."}, func(_ context.Context, in orm.CursorRequest[M]) (bool, error) { return in.Validate() == nil, nil })
	return validation.Embed(validation.Bail(validation.Rules(size, validation.Min(1), validation.Max(config.MaximumSize)), valid), func(in parameters[F, orm.CursorRequest[M]]) orm.CursorRequest[M] { return in.Page })
}
