package reporting

import (
	"context"

	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/rows"
	"github.com/alexchangmy/anvil/datatable"
	anvilhttp "github.com/alexchangmy/anvil/http"
)

var LevelsRead = auth.NewCapability(auth.DefinePermission("levels.read", func(_ context.Context, operator Operator) (bool, error) {
	return operator.CanView, nil
}), auth.ScopeReads)

var LevelsExport = auth.NewCapability(auth.DefinePermission("levels.export", func(_ context.Context, operator Operator) (bool, error) {
	return operator.CanExport, nil
}), auth.ScopeExports)

// doc-example:begin restricted-table
var RestrictedLevels = datatable.Restrict(restrictedLevelSpec(), LevelsRead, LevelsExport)

func RestrictedLevelRoutes(group anvilhttp.Scope, config datatable.RoutesConfig[Operator, auth.Guard[Operator]]) ([]anvilhttp.RouteRegistration, error) {
	return RestrictedLevels.Routes(group, config)
}

// doc-example:end restricted-table

func restrictedLevelSpec() datatable.Spec[Member, NumericLevelRow, auth.Guard[Operator]] {
	levels := numericLevelSpec()
	return datatable.Spec[Member, NumericLevelRow, auth.Guard[Operator]]{
		ID: "reports.restricted_levels", Row: levels.Row, Columns: levels.Columns, Stable: levels.Stable, Exports: true,
		// doc-example:begin restricted-source
		Source: func(ctx context.Context, guard auth.Guard[Operator]) (rows.SelectionSource[Member], error) {
			operator, err := guard.Require(ctx)
			if err != nil {
				return nil, err
			}
			return rows.From(MemberModels.Query().Where(orm.Eq(MemberModels.TenantID, operator.TenantID))), nil
		},
		// doc-example:end restricted-source
	}
}
