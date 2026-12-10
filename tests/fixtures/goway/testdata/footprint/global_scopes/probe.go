package global_scopes

import (
	n "anvil.test/goway/models/reads"
	"context"
	"github.com/alexchangmy/anvil/database/orm"
)

func Plan(ctx context.Context) (orm.Statement, error) {
	relation := orm.WithoutPivotGlobalScopes(orm.WithoutRelationGlobalScope(n.MemberGroups, n.GroupTenant(n.Groups)))
	q := orm.WithoutGlobalScope(n.Members.Query(), n.MemberTenant(n.Members)).Where(orm.Has(relation))
	return orm.Compile(orm.WithScopeContext(q, ctx))
}
