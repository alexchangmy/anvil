package ormquerytest

import "github.com/alexchangmy/anvil/database/orm"

import (
	"errors"
	"testing"

	"github.com/alexchangmy/anvil/database/codec"
	"github.com/alexchangmy/anvil/fault"
	"github.com/alexchangmy/anvil/internal/sqlowner"
)

func TestCodecCapabilityAcceptsOnlyValidCodecOptions(t *testing.T) {
	if err := orm.AnvilCodec(orm.Codec(codec.String[string]()), sqlowner.Metadata()).Validate(); err != nil {
		t.Fatal("issued metadata capability rejected a codec", err)
	}
	for _, seal := range []sqlowner.MetadataSeal{sqlowner.Metadata(), {}} {
		if err := orm.AnvilCodec(orm.ColumnOption[string]{}, seal).Validate(); !errors.Is(err, fault.Invalid) {
			t.Fatal("empty codec option accepted", err)
		}
	}
	if err := orm.AnvilCodec(orm.Codec(codec.String[string]()), sqlowner.MetadataSeal{}).Validate(); !errors.Is(err, fault.Invalid) {
		t.Fatal("unissued capability accepted", err)
	}
}
