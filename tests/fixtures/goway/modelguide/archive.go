package modelguide

import (
	"context"
	"strings"
	"time"

	"anvil.test/goway/models/hooks"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	"github.com/alexchangmy/anvil/database/orm/expr"
	"github.com/alexchangmy/anvil/database/orm/rows"
)

//anvil:model table=guide_member_archives var=Archives key=ID
type ArchivedMember struct {
	ID        int64  `anvil:"member=ID,key-role=primary"`
	Name      string `anvil:"input=string"`
	Body      []byte
	CreatedAt time.Time `anvil:"role=created-at"`
	UpdatedAt time.Time `anvil:"role=updated-at"`
}

func (ArchivedMember) MutateName(name string) (string, error) {
	return strings.TrimSpace(name), nil
}

func CopyMembers(ctx context.Context, tx *database.Tx) (int64, error) {
	source, destination := hooks.Members, Archives
	return rows.InsertFrom(rows.From(source.Query()), destination.Query(),
		rows.MapInsert(destination.ID, expr.Value(source.Key())),
		rows.MapInsert(destination.Body, expr.Value(source.Body)),
		rows.MapInsert(destination.CreatedAt, expr.Value(source.CreatedAt))).
		Values(orm.Set(destination.Name, "copy")).Exec(ctx, tx)
}
