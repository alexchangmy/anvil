package orm

import (
	"reflect"

	"github.com/alexchangmy/anvil/internal/ormcore"
	"github.com/alexchangmy/anvil/internal/querycore"
	"github.com/alexchangmy/anvil/internal/sqlowner"
)

// AnvilInsertMapping binds a framework expression to its destination. Example: AnvilInsertMapping[User,Archive](mapping,sqlowner.Expressions()).
func AnvilInsertMapping[S, M any](m ormcore.ModelMapping, seal sqlowner.ExpressionSeal) InsertMapping[S, M] {
	if !seal.Valid() {
		m = ormcore.ModelMapping{Err: invalid("invalid SQL owner capability")}
	}
	return InsertMapping[S, M]{core: m}
}

// AnvilUpdateMapping binds a framework expression to its destination. Example: AnvilUpdateMapping[Archive,User](mapping,sqlowner.Expressions()).
func AnvilUpdateMapping[S, M any](m ormcore.ModelMapping, seal sqlowner.ExpressionSeal) UpdateMapping[S, M] {
	if !seal.Valid() {
		m = ormcore.ModelMapping{Err: invalid("invalid SQL owner capability")}
	}
	return UpdateMapping[S, M]{core: m}
}

// AnvilSourceKey binds a framework expression to a stored primary key. Example: AnvilSourceKey[Archive,User](mapping,sqlowner.Expressions()).
func AnvilSourceKey[S, M any](m ormcore.ModelMapping, seal sqlowner.ExpressionSeal) SourceKey[S, M] {
	if !seal.Valid() {
		m = ormcore.ModelMapping{Err: invalid("invalid SQL owner capability")}
	}
	return SourceKey[S, M]{core: m}
}

// AnvilInsertFrom creates a source insertion plan. Example: AnvilInsertFrom[User](Archives.Query(),source,sqlowner.Queries()).
func AnvilInsertFrom[S, M any](q Query[M], source ormcore.Source, seal sqlowner.QuerySeal) InsertSelect[S, M] {
	return InsertSelect[S, M]{plan: newSourceWrite(q.state, source, reflect.TypeFor[S](), querycore.InsertModel, seal)}
}

// AnvilUpdateFrom creates a source update plan. Example: AnvilUpdateFrom[Archive](Users.Query(),source,sqlowner.Queries()).
func AnvilUpdateFrom[S, M any](q Query[M], source ormcore.Source, seal sqlowner.QuerySeal) UpdateSource[S, M] {
	return UpdateSource[S, M]{plan: newSourceWrite(q.state, source, reflect.TypeFor[S](), querycore.UpdateModel, seal)}
}

// AnvilDeleteUsing creates a source removal plan with explicit visibility. Example: AnvilDeleteUsing[Archive](Users.Query(),source,false,SoftDeletable[User]{},sqlowner.Queries()).
func AnvilDeleteUsing[S, M any](q Query[M], source ormcore.Source, force bool, soft SoftDeletable[M], seal sqlowner.QuerySeal) DeleteSource[S, M] {
	kind := querycore.DeleteModel
	if force {
		if err := checkSoftDelete(soft.capability, q.state.table); err != nil {
			return DeleteSource[S, M]{plan: sourceWritePlan{err: err}}
		}
		kind = querycore.ForceDeleteModel
	}
	return DeleteSource[S, M]{plan: newSourceWrite(q.state, source, reflect.TypeFor[S](), kind, seal)}
}
func newSourceWrite(q queryState, source ormcore.Source, scope reflect.Type, kind querycore.MutationKind, seal sqlowner.QuerySeal) sourceWritePlan {
	if !seal.Valid() {
		return sourceWritePlan{err: invalid("invalid SQL owner capability")}
	}
	if source.Scope != scope {
		return sourceWritePlan{err: invalid("source write has a different source scope")}
	}
	return sourceWritePlan{query: q, source: source, kind: kind}
}
