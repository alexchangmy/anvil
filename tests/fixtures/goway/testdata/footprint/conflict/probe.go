package conflictprobe

import (
	"anvil.test/goway/coremodels"
	h "anvil.test/goway/models/hooks"
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/value"
)

func One(ctx context.Context, db database.Transactor) (value.Optional[h.Member], error) {
	t := h.Members
	p := orm.OnConflict(orm.ConflictKey(t.Key())).DoUpdate(orm.ConflictIncoming(t.Name), orm.ConflictSet(t.Note, coremodels.LabelInput{Text: "label"})).Where(orm.Ne(t.Name, "locked"))
	return orm.Upsert(ctx, db, t.Query(), p, orm.Set(t.Key(), 1), orm.Set(t.Name, "name"), orm.Set(t.Body, []byte{1}))
}
func Many(ctx context.Context, db database.Transactor) ([]h.Member, error) {
	t := h.Members
	p := orm.OnConflictConstraint[h.Member]("hook_members_pkey").DoNothing()
	return orm.UpsertMany(ctx, db, t.Query(), p, [][]orm.Assignment[h.Member]{{orm.Set(t.Key(), 2), orm.Set(t.Body, []byte{1})}})
}
