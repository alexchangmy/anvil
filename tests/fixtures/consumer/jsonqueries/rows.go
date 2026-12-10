package jsonqueries

import "github.com/alexchangmy/anvil/database"

import (
	"github.com/alexchangmy/anvil/database/codec"
	"github.com/alexchangmy/anvil/database/orm"

	"github.com/alexchangmy/anvil/database/orm/rows"
	"github.com/alexchangmy/anvil/value"
)

type SnapshotColumns struct {
	rows.Row[Snapshot]
	ID         rows.Field[Snapshot, int]
	Settings   rows.Field[Snapshot, value.JSON[Preferences]]
	Kind       rows.Field[Snapshot, database.JSONKind]
	BackupKind rows.Field[Snapshot, value.Nullable[database.JSONKind]]
	Matches    rows.Field[Snapshot, value.Nullable[bool]]
}

var Snapshots = rows.Define(func(b rows.Builder[Snapshot], r *Snapshot) SnapshotColumns {
	kind := orm.Codec(codec.String[database.JSONKind]().Validated(database.JSONKind.Validate))
	return SnapshotColumns{Row: b.Row(), ID: rows.NumberOf(b, &r.ID),
		Settings: rows.FieldOf(b, &r.Settings, orm.Codec(codec.JSON[Preferences]())),
		Kind:     rows.FieldOf(b, &r.Kind, kind), BackupKind: rows.NullableFieldOf(b, &r.BackupKind, kind),
		Matches: rows.NullableFieldOf(b, &r.Matches, orm.Codec(codec.Bool[bool]())),
	}
})
