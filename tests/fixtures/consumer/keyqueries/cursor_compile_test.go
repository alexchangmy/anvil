package keyqueries_test

import (
	"anvil.test/consumer/keyqueries"
	"errors"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
	"github.com/alexchangmy/anvil/fault"
	"testing"
)

func testComputedCursorKey(t *testing.T) {
	// A computed cursor key must first become a declared output field.
	cursor := rows.CursorFor(rows.RecordOf(buckets()))
	bucket := rows.At(cursor.Scope(), keyqueries.BucketCounts.Bucket)
	if _, err := rows.CompileCursor(cursor.OrderBy(expr.Asc(bucket)).UniqueBy(expr.Group(expr.ParamOf(bucket, 1)))); !errors.Is(err, fault.Invalid) {
		t.Fatal("computed cursor key accepted without a declared output field", err)
	}
	if err := rows.PreflightCursor(t.Context(), cursor.OrderBy(expr.Asc(bucket)).UniqueBy(expr.Group(expr.ParamOf(bucket, 1)))); !errors.Is(err, fault.Invalid) {
		t.Fatal("computed cursor key accepted by preflight", err)
	}
}
