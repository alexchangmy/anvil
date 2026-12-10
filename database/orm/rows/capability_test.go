package rows_test

import "github.com/alexchangmy/anvil/database/orm/rows"

import (
	"errors"
	"testing"

	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/fault"
	"github.com/alexchangmy/anvil/internal/sqlowner"
)

func TestScopeBridgeRejectsZeroCapabilityWithValidMetadata(t *testing.T) {
	m := declareMembers()
	source := rows.As[left](m.Query(), "m")
	metadata := expr.AnvilScopeData(rows.Scope(source), sqlowner.Expressions())
	var zero sqlowner.ExpressionSeal
	rejected := expr.AnvilScope[rows.Alias[left, member], member](metadata, zero)
	actual := expr.AnvilScopeData(rejected, sqlowner.Expressions())
	if !errors.Is(actual.Err, fault.Invalid) || actual.Owner != nil || actual.Table != "" {
		t.Fatal("zero seal adopted scope", actual)
	}
}

func TestModelBridgesRejectZeroCapabilityWithValidMetadata(t *testing.T) {
	o := declareOrders()
	amount := expr.Value(o.MemberID)
	predicate := expr.AnvilPredicate(expr.Eq(amount, 1), sqlowner.Expressions())
	orderBy := expr.AnvilOrder(expr.Asc(amount), sqlowner.Expressions())
	var zero sqlowner.QuerySeal
	for _, q := range []orm.Query[order]{orm.AnvilWhere(o.Query(), predicate, zero), orm.AnvilOrderBy(o.Query(), orderBy, zero)} {
		state := &driverState{}
		got, err := orm.All(t.Context(), openTest(t, state), q)
		if !errors.Is(err, fault.Invalid) || got != nil || state.sql != "" {
			t.Fatal("zero capability applied valid metadata", got, err, state.sql)
		}
	}
}

func TestNullableScopeBridgesRejectZeroCapability(t *testing.T) {
	m := declareMembers()
	a, b := rows.As[left](m.Query(), "a"), rows.As[right](m.Query(), "b")
	j := rows.LeftJoin(a, b, rows.On(expr.At(rows.Scope(a), m.ID), expr.At(rows.Scope(b), m.ID)))
	scope := rows.NullableRightScope(j, rows.Scope(b))
	metadata := expr.AnvilNullableScopeData(scope, sqlowner.Expressions())
	var zero sqlowner.ExpressionSeal
	rejected := expr.AnvilNullableScope[rows.Left[rows.Alias[left, member], rows.Alias[right, member]], member](metadata, zero)
	actual := expr.AnvilNullableScopeData(rejected, sqlowner.Expressions())
	if !errors.Is(actual.Err, fault.Invalid) || actual.Owner != nil {
		t.Fatal("zero capability adopted metadata", actual)
	}
	actual = expr.AnvilNullableScopeData(scope, zero)
	if !errors.Is(actual.Err, fault.Invalid) || actual.Owner != nil {
		t.Fatal("zero capability exposed metadata", actual)
	}
}

func TestSubqueryBridgesRejectZeroCapabilities(t *testing.T) {
	m := declareMembers()
	v := expr.AsSelected(expr.Row(expr.Value(m.ID)))
	row := expr.Value(m.ID)
	core := expr.AnvilSelected(v, sqlowner.Expressions())
	column := expr.AnvilSelectedColumn(v, sqlowner.Expressions())
	var zero sqlowner.ExpressionSeal
	if expr.AnvilRowValue(row, zero).Node != nil || expr.AnvilSelectedColumn(v, zero).Bind != nil {
		t.Fatal("zero capability exposed expression data")
	}
	selected := expr.AnvilSelectedValue[member](core, column, zero)
	restored := expr.AnvilRowExpression[member](core, column, zero)
	if !errors.Is(expr.AnvilSelected(selected, sqlowner.Expressions()).Err, fault.Invalid) || !errors.Is(expr.AnvilRowValue(restored, sqlowner.Expressions()).Err, fault.Invalid) {
		t.Fatal("zero capability adopted a value")
	}
	predicate := expr.AnvilPredicateValue[member](expr.AnvilPredicate(expr.Eq(row, 1), sqlowner.Expressions()), zero)
	if !errors.Is(expr.AnvilPredicate(predicate, sqlowner.Expressions()).Err, fault.Invalid) {
		t.Fatal("zero capability adopted predicate")
	}
}
