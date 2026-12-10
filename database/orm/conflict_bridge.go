package orm

import (
	"github.com/alexchangmy/anvil/internal/safeerror"

	"github.com/alexchangmy/anvil/internal/ormcore"
	"github.com/alexchangmy/anvil/internal/sqlowner"
)

// AnvilConflictData supplies policy data to the expression owner. Example: AnvilConflictData(policy,sqlowner.Expressions()).
func AnvilConflictData[M any](policy Conflict[M], seal sqlowner.ExpressionSeal) ormcore.ConflictPolicy {
	if !seal.Valid() {
		return ormcore.ConflictPolicy{Err: invalid("invalid SQL owner capability")}
	}
	var owner any
	if policy.state.owner != nil {
		owner = policy.state.owner
	}
	return ormcore.ConflictPolicy{Policy: policy.state.core, Owner: owner, Err: policy.state.err}
}

// AnvilConflict binds a framework-built policy to its declaration. Example: AnvilConflict[User](metadata,sqlowner.Expressions()).
func AnvilConflict[M any](metadata ormcore.ConflictPolicy, seal sqlowner.ExpressionSeal) Conflict[M] {
	if !seal.Valid() {
		return Conflict[M]{state: conflictPolicy{err: invalid("invalid SQL owner capability")}}
	}
	owner, ok := metadata.Owner.(*tableCore)
	if metadata.Owner != nil && !ok {
		metadata.Err = safeerror.Join("operation failed", metadata.Err, invalid("invalid conflict declaration"))
	}
	return Conflict[M]{state: conflictPolicy{core: metadata.Policy, owner: owner, err: metadata.Err}}
}

// AnvilConflictUpdate binds a framework-built calculation to its destination. Example: AnvilConflictUpdate[User](metadata,sqlowner.Expressions()).
func AnvilConflictUpdate[M any](metadata ormcore.ConflictAssignment, seal sqlowner.ExpressionSeal) ConflictUpdate[M] {
	if !seal.Valid() {
		return ConflictUpdate[M]{state: conflictUpdate{err: invalid("invalid SQL owner capability")}}
	}
	owner, ok := metadata.Owner.(*tableCore)
	if !ok || owner == nil {
		metadata.Err = safeerror.Join("operation failed", metadata.Err, invalid("invalid conflict destination"))
	}
	return ConflictUpdate[M]{state: conflictUpdate{update: metadata.Update, owner: owner, err: metadata.Err}}
}
